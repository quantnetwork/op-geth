// Copyright 2025 The go-ethereum Authors
// This file is part of the go-ethereum library.
//
// The go-ethereum library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// The go-ethereum library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the go-ethereum library. If not, see <http://www.gnu.org/licenses/>.

package eth

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"math/big"
	"reflect"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/beacon/engine"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/consensus/beacon"
	"github.com/ethereum/go-ethereum/consensus/ethash"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/core/txpool"
	"github.com/ethereum/go-ethereum/core/txpool/blobpool"
	"github.com/ethereum/go-ethereum/core/txpool/legacypool"
	"github.com/ethereum/go-ethereum/core/txpool/locals"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/eth/ethconfig"
	"github.com/ethereum/go-ethereum/internal/ethapi"
	"github.com/ethereum/go-ethereum/miner"
	"github.com/ethereum/go-ethereum/node"
	"github.com/ethereum/go-ethereum/p2p"
	"github.com/ethereum/go-ethereum/params"
	"github.com/holiman/uint256"
	"github.com/naoina/toml"
)

var (
	key, _  = crypto.HexToECDSA("b71c71a67e1177ad4e901695e1b4b9ee17ae16c6668d313eac2f96dbcda3f291")
	address = crypto.PubkeyToAddress(key.PublicKey)
	funds   = big.NewInt(1000_000_000_000_000)
	gspec   = &core.Genesis{
		Config: params.MergedTestChainConfig,
		Alloc: types.GenesisAlloc{
			address: {Balance: funds},
		},
		Difficulty: common.Big0,
		BaseFee:    big.NewInt(params.InitialBaseFee),
	}
	signer = types.LatestSignerForChainID(gspec.Config.ChainID)
)

func initBackend(withLocal bool) *EthAPIBackend {
	var (
		// Create a database pre-initialize with a genesis block
		db     = rawdb.NewMemoryDatabase()
		engine = beacon.New(ethash.NewFaker())
	)
	chain, _ := core.NewBlockChain(db, nil, gspec, nil, engine, vm.Config{}, nil)

	txconfig := legacypool.DefaultConfig
	txconfig.Journal = "" // Don't litter the disk with test journals

	blobPool := blobpool.New(blobpool.Config{Datadir: ""}, chain, nil)
	legacyPool := legacypool.New(txconfig, chain)
	txpool, _ := txpool.New(txconfig.PriceLimit, chain, []txpool.SubPool{legacyPool, blobPool}, nil)

	eth := &Ethereum{
		blockchain: chain,
		txPool:     txpool,
	}
	if withLocal {
		eth.localTxTracker = locals.New("", time.Minute, gspec.Config, txpool)
	}
	return &EthAPIBackend{
		eth: eth,
	}
}

func makeTx(nonce uint64, gasPrice *big.Int, amount *big.Int, key *ecdsa.PrivateKey) *types.Transaction {
	if gasPrice == nil {
		gasPrice = big.NewInt(params.GWei)
	}
	if amount == nil {
		amount = big.NewInt(1000)
	}
	tx, _ := types.SignTx(types.NewTransaction(nonce, common.Address{0x00}, amount, params.TxGas, gasPrice, nil), signer, key)
	return tx
}

type unsignedAuth struct {
	nonce uint64
	key   *ecdsa.PrivateKey
}

func pricedSetCodeTx(nonce uint64, gaslimit uint64, gasFee, tip *uint256.Int, key *ecdsa.PrivateKey, unsigned []unsignedAuth) *types.Transaction {
	var authList []types.SetCodeAuthorization
	for _, u := range unsigned {
		auth, _ := types.SignSetCode(u.key, types.SetCodeAuthorization{
			ChainID: *uint256.MustFromBig(gspec.Config.ChainID),
			Address: common.Address{0x42},
			Nonce:   u.nonce,
		})
		authList = append(authList, auth)
	}
	return pricedSetCodeTxWithAuth(nonce, gaslimit, gasFee, tip, key, authList)
}

func pricedSetCodeTxWithAuth(nonce uint64, gaslimit uint64, gasFee, tip *uint256.Int, key *ecdsa.PrivateKey, authList []types.SetCodeAuthorization) *types.Transaction {
	return types.MustSignNewTx(key, signer, &types.SetCodeTx{
		ChainID:    uint256.MustFromBig(gspec.Config.ChainID),
		Nonce:      nonce,
		GasTipCap:  tip,
		GasFeeCap:  gasFee,
		Gas:        gaslimit,
		To:         common.Address{},
		Value:      uint256.NewInt(100),
		Data:       nil,
		AccessList: nil,
		AuthList:   authList,
	})
}

func TestMinerGasPrice(t *testing.T) {
	if miner.DefaultConfig.GasPrice.Cmp(big.NewInt(1)) != 0 {
		t.Fatalf("default miner gas price = %v, want 1", miner.DefaultConfig.GasPrice)
	}
	for _, price := range []*big.Int{nil, big.NewInt(-1)} {
		if got := sanitizeMinerGasPrice(price); got.Cmp(big.NewInt(1)) != 0 {
			t.Errorf("sanitized miner gas price for %v = %v, want 1", price, got)
		}
	}
}

func newFeeBackend(t *testing.T, cfg ethconfig.Config) *Ethereum {
	t.Helper()
	stack, err := node.New(&node.Config{P2P: p2p.Config{NoDiscovery: true, NoDial: true}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { stack.Close() })

	// Use a pre-Holocene OP chain so the pending block uses the chain's elasticity.
	config := *params.OptimismTestConfig
	config.HoloceneTime, config.IsthmusTime, config.PragueTime = nil, nil, nil
	op := *config.Optimism
	op.EIP1559Elasticity = 1
	config.Optimism = &op
	genesis := *gspec
	genesis.Config, genesis.BaseFee = &config, new(big.Int)
	cfg.Genesis = &genesis
	cfg.TxPool.Journal = ""
	cfg.Miner.RollupComputePendingBlock = true
	backend, err := New(stack, &cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := stack.Start(); err != nil {
		t.Fatal(err)
	}
	return backend
}

func TestFeeFloorConfig(t *testing.T) {
	t.Run("omitted txpool", func(t *testing.T) {
		checkZeroTipAdmission(t, newFeeBackend(t, ethconfig.Config{}), true)
	})

	zeroPool := legacypool.DefaultConfig
	zeroPool.SetPriceLimit(0)
	for _, tc := range []struct {
		name               string
		pool               legacypool.Config
		zeroMiner, zeroGPO bool
		wantAdmission      bool
	}{
		{"defaults", legacypool.DefaultConfig, false, false, false},
		{"zero value", legacypool.Config{}, false, false, true},
		{"partial", legacypool.Config{PriceBump: 15}, false, false, true},
		{"pool only", zeroPool, false, false, true},
		{"miner only", legacypool.DefaultConfig, true, false, false},
		{"gpo only", legacypool.DefaultConfig, false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := ethconfig.Defaults
			cfg.TxPool = tc.pool
			if tc.zeroMiner {
				cfg.Miner.GasPrice = new(big.Int)
			}
			if tc.zeroGPO {
				cfg.GPO.MinSuggestedPriorityFee = new(big.Int)
			}
			backend := newFeeBackend(t, cfg)
			checkZeroTipAdmission(t, backend, tc.wantAdmission)
			if backend.gasPrice.Cmp(cfg.Miner.GasPrice) != 0 {
				t.Fatalf("miner gas price = %v, want %v", backend.gasPrice, cfg.Miner.GasPrice)
			}
			if block, _, _ := backend.miner.Pending(); block == nil || len(block.Transactions()) != 0 {
				t.Fatal("expected an empty pending block")
			}
			tip, err := backend.APIBackend.SuggestGasTipCap(context.Background())
			if err != nil || tip.Cmp(cfg.GPO.MinSuggestedPriorityFee) != 0 {
				t.Errorf("suggested tip = %v, %v, want %v", tip, err, cfg.GPO.MinSuggestedPriorityFee)
			}
		})
	}
}

func checkZeroTipAdmission(t *testing.T, backend *Ethereum, want bool) {
	t.Helper()
	tx := makeTx(0, new(big.Int), new(big.Int), key)
	err := backend.txPool.Add([]*types.Transaction{tx}, true)[0]
	if want && err != nil {
		t.Fatalf("zero-tip transaction rejected: %v", err)
	}
	if !want && !errors.Is(err, txpool.ErrTxGasPriceTooLow) {
		t.Fatalf("expected low gas price error, got %v", err)
	}
}

func TestTxPoolTOML(t *testing.T) {
	// Match geth's case-sensitive field names and exercise ethconfig's generated codec.
	settings := toml.Config{
		NormFieldName: func(_ reflect.Type, key string) string { return key },
		FieldToKey:    func(_ reflect.Type, field string) string { return field },
	}
	type config struct{ Eth ethconfig.Config }
	for _, tc := range []struct {
		input string
		want  uint64
	}{
		{"[Eth]", 1},
		{"[Eth.TxPool]\nPriceBump = 15", 0},
		{"[Eth.TxPool]\nPriceLimit = 0", 0},
		{"[Eth.TxPool]\nPriceLimit = 5", 5},
	} {
		t.Run(tc.input, func(t *testing.T) {
			cfg := config{Eth: ethconfig.Defaults}
			if err := settings.Unmarshal([]byte(tc.input), &cfg); err != nil {
				t.Fatal(err)
			}
			if got := cfg.Eth.TxPool.PriceLimit; got != tc.want {
				t.Fatalf("decoded price limit = %d, want %d", got, tc.want)
			}
			data, err := settings.Marshal(&cfg)
			if err != nil {
				t.Fatal(err)
			}
			roundTrip := config{Eth: ethconfig.Defaults}
			if err := settings.Unmarshal(data, &roundTrip); err != nil {
				t.Fatal(err)
			}
			if got := roundTrip.Eth.TxPool.PriceLimit; got != tc.want {
				t.Fatalf("round-trip price limit = %d, want %d", got, tc.want)
			}
			checkZeroTipAdmission(t, newFeeBackend(t, roundTrip.Eth), tc.want == 0)
		})
	}
}

func TestZeroFeeTransactions(t *testing.T) {
	cfg := ethconfig.Defaults
	cfg.TxPool.SetPriceLimit(0)
	cfg.Miner.GasPrice = new(big.Int)
	cfg.Miner.Recommit = 100 * time.Millisecond
	cfg.GPO.MinSuggestedPriorityFee = new(big.Int)
	backend := newFeeBackend(t, cfg)
	config := backend.blockchain.Config()
	pool := backend.txPool
	txs := []*types.Transaction{
		makeTx(0, new(big.Int), new(big.Int), key),
		types.MustSignNewTx(key, signer, &types.DynamicFeeTx{
			ChainID: config.ChainID, Nonce: 1, To: &common.Address{}, Gas: params.TxGas,
			GasFeeCap: new(big.Int), GasTipCap: new(big.Int),
		}),
	}
	txAPI := ethapi.NewTransactionAPI(backend.APIBackend, new(ethapi.AddrLocker))
	for i, tx := range txs {
		raw, err := tx.MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		if hash, err := txAPI.SendRawTransaction(context.Background(), raw); err != nil || hash != tx.Hash() {
			t.Fatalf("eth_sendRawTransaction %d: got %v, %v, want %v", i, hash, err, tx.Hash())
		}
	}
	if err := pool.Sync(); err != nil {
		t.Fatal(err)
	}
	pending := pool.Pending(txpool.PendingFilter{MinTip: new(uint256.Int), BaseFee: new(uint256.Int)})[address]
	if len(pending) != len(txs) || pending[0].Hash != txs[0].Hash() || pending[1].Hash != txs[1].Hash() {
		t.Fatalf("expected both zero-fee transactions pending, got %v", pending)
	}

	block, _, _ := backend.miner.Pending()
	if block == nil || block.BaseFee().Sign() != 0 || len(block.Transactions()) != len(txs) {
		t.Fatal("expected both transactions in a zero-base-fee pending block")
	}

	parent := backend.blockchain.CurrentBlock()
	payload, err := backend.miner.BuildPayload(&miner.BuildPayloadArgs{
		Parent: parent.Hash(), Timestamp: parent.Time + 2, GasLimit: &parent.GasLimit,
		Version: engine.PayloadV3, Withdrawals: types.Withdrawals{}, BeaconRoot: new(common.Hash),
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	// Resolving immediately interrupts transaction selection on OP Stack.
	payload.WaitFull()
	envelope := payload.ResolveFull()
	if envelope == nil || envelope.ExecutionPayload.BaseFeePerGas.Sign() != 0 || len(envelope.ExecutionPayload.Transactions) != len(txs) {
		t.Fatal("expected both transactions in a zero-base-fee payload")
	}

	api := ethapi.NewEthereumAPI(backend.APIBackend)
	if price, err := api.GasPrice(context.Background()); err != nil || price.ToInt().Sign() != 0 {
		t.Errorf("eth_gasPrice = %v, %v, want 0", price, err)
	}
	if tip, err := api.MaxPriorityFeePerGas(context.Background()); err != nil || tip.ToInt().Sign() != 0 {
		t.Errorf("eth_maxPriorityFeePerGas = %v, %v, want 0", tip, err)
	}
}

func TestSendTx(t *testing.T) {
	testSendTx(t, false)
	testSendTx(t, true)
}

func testSendTx(t *testing.T, withLocal bool) {
	b := initBackend(withLocal)

	txA := pricedSetCodeTx(0, 250000, uint256.NewInt(params.GWei), uint256.NewInt(params.GWei), key, []unsignedAuth{
		{
			nonce: 0,
			key:   key,
		},
	})
	b.SendTx(context.Background(), txA)

	txB := makeTx(1, nil, nil, key)
	err := b.SendTx(context.Background(), txB)

	if withLocal {
		if err != nil {
			t.Fatalf("Unexpected error sending tx: %v", err)
		}
	} else {
		if !errors.Is(err, txpool.ErrInflightTxLimitReached) {
			t.Fatalf("Unexpected error, want: %v, got: %v", txpool.ErrInflightTxLimitReached, err)
		}
	}
}
