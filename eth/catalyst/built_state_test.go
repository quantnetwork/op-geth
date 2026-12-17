package catalyst

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/beacon/engine"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/consensus/misc/eip1559"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/core/vm/program"
	"github.com/ethereum/go-ethereum/eth/ethconfig"
	"github.com/ethereum/go-ethereum/miner"
	"github.com/ethereum/go-ethereum/params"
	"github.com/stretchr/testify/require"
)

type countingProcessor struct {
	core.Processor
	calls int
}

func (p *countingProcessor) Process(ctx context.Context, b *types.Block, s *state.StateDB, cfg vm.Config) (*core.ProcessResult, error) {
	p.calls++
	return p.Processor.Process(ctx, b, s, cfg)
}

var storageContract = common.Address{0x42, 0x23}

func startReuseNode(t *testing.T, reuse bool) (*ConsensusAPI, *countingProcessor) {
	t.Helper()
	genesis := equalTimestampGenesis(true)
	// Store calldata[0:32] in slot zero and emit a log.
	genesis.Alloc[storageContract] = types.Account{Code: common.FromHex("60003560005560006000a000"), Balance: new(big.Int)}
	return startReuseNodeWithGenesis(t, reuse, genesis)
}

func startReuseNodeWithGenesis(t *testing.T, reuse bool, genesis *core.Genesis) (*ConsensusAPI, *countingProcessor) {
	t.Helper()
	cfg := &ethconfig.Config{Genesis: genesis, SyncMode: ethconfig.FullSync, TrieTimeout: time.Minute, TrieDirtyCache: 256, TrieCleanCache: 256, Miner: miner.DefaultConfig}
	cfg.Miner.ReuseBuiltState = reuse
	n, service := startEthServiceWithConfigFn(t, nil, cfg)
	t.Cleanup(func() { n.Close() })
	chain := service.BlockChain()
	p := &countingProcessor{Processor: chain.Processor()}
	chain.SetBlockValidatorAndProcessorForTesting(chain.Validator(), p)
	return newConsensusAPIWithoutHeartbeat(service), p
}

func buildDeposit(t *testing.T, api *ConsensusAPI, value byte, noPool bool) *engine.ExecutableData {
	t.Helper()
	parent := api.eth.BlockChain().CurrentBlock()
	tx, err := types.NewTx(&types.DepositTx{
		To: &storageContract, Gas: 100_000, Data: []byte{value}, SourceHash: common.Hash{value},
	}).MarshalBinary()
	require.NoError(t, err)
	resp, err := api.ForkchoiceUpdatedV3(engine.ForkchoiceStateV1{HeadBlockHash: parent.Hash()}, &engine.PayloadAttributes{
		Timestamp: parent.Time + 1, Withdrawals: []*types.Withdrawal{}, BeaconRoot: &common.Hash{},
		Transactions: [][]byte{tx}, NoTxPool: noPool, GasLimit: &parent.GasLimit,
		EIP1559Params: eip1559.EncodeHolocene1559Params(250, 6),
	})
	require.NoError(t, err)
	require.NotNil(t, resp.PayloadID)
	env, err := api.GetPayloadV3(*resp.PayloadID)
	require.NoError(t, err)
	return env.ExecutionPayload
}

func insertDeposit(t *testing.T, api *ConsensusAPI, data *engine.ExecutableData) {
	t.Helper()
	head := api.eth.BlockChain().CurrentBlock().Hash()
	status, err := api.NewPayloadV3(t.Context(), *data, []common.Hash{}, &common.Hash{})
	require.NoError(t, err)
	require.Equal(t, engine.VALID, status.Status)
	require.Equal(t, head, api.eth.BlockChain().CurrentBlock().Hash())
}

func chooseDeposit(t *testing.T, api *ConsensusAPI, data *engine.ExecutableData, value byte) types.Receipts {
	t.Helper()
	resp, err := api.ForkchoiceUpdatedV3(engine.ForkchoiceStateV1{HeadBlockHash: data.BlockHash}, nil)
	require.NoError(t, err)
	require.Equal(t, engine.VALID, resp.PayloadStatus.Status)
	chain := api.eth.BlockChain()
	require.Equal(t, data.BlockHash, chain.CurrentBlock().Hash())
	s, err := chain.State()
	require.NoError(t, err)
	require.Equal(t, common.Hash{value}, s.GetState(storageContract, common.Hash{}))
	return chain.GetReceiptsByHash(data.BlockHash)
}

func TestReuseBuiltState(t *testing.T) {
	local, fast := startReuseNode(t, true)
	control, replay := startReuseNode(t, false)
	verifier, remote := startReuseNode(t, true)
	for i, noPool := range []bool{false, true} {
		value := byte(i + 1)
		data := buildDeposit(t, local, value, noPool)
		require.Equal(t, data.BlockHash, buildDeposit(t, control, value, noPool).BlockHash)
		for _, api := range []*ConsensusAPI{local, control, verifier} {
			insertDeposit(t, api, data)
		}
		require.Zero(t, fast.calls)
		require.Equal(t, i+1, replay.calls)
		require.Equal(t, i+1, remote.calls)
		want := chooseDeposit(t, control, data, value)
		require.Len(t, want, 1)
		require.Len(t, want[0].Logs, 1)
		require.Equal(t, want, chooseDeposit(t, local, data, value))
		require.Equal(t, want, chooseDeposit(t, verifier, data, value))
	}
}

func TestReuseBuiltStateReorg(t *testing.T) {
	api, processor := startReuseNode(t, true)
	first := buildDeposit(t, api, 1, true)
	second := buildDeposit(t, api, 2, true)
	insertDeposit(t, api, first) // superseded
	require.Equal(t, 1, processor.calls)
	insertDeposit(t, api, second)
	require.Equal(t, 1, processor.calls)
	chooseDeposit(t, api, first, 1)
	chooseDeposit(t, api, second, 2)
}

func TestReuseBuiltStateModified(t *testing.T) {
	api, processor := startReuseNode(t, true)
	data := buildDeposit(t, api, 1, true)
	modified := *data
	modified.Random[0]++
	b, err := engine.ExecutableDataToBlockNoHash(modified, []common.Hash{}, &common.Hash{}, nil, api.eth.BlockChain().Config())
	require.NoError(t, err)
	modified.BlockHash = b.Hash()
	require.NotEqual(t, data.BlockHash, modified.BlockHash)
	insertDeposit(t, api, &modified)
	require.Equal(t, 1, processor.calls)
	// A self-consistent block hash does not excuse a bogus state root.
	modified.StateRoot[0]++
	b, err = engine.ExecutableDataToBlockNoHash(modified, []common.Hash{}, &common.Hash{}, nil, api.eth.BlockChain().Config())
	require.NoError(t, err)
	modified.BlockHash = b.Hash()
	status, err := api.NewPayloadV3(t.Context(), modified, []common.Hash{}, &common.Hash{})
	require.NoError(t, err)
	require.Equal(t, engine.INVALID, status.Status)
	require.Equal(t, 2, processor.calls)
	insertDeposit(t, api, data)
	require.Equal(t, 2, processor.calls)
}

func TestReuseBuiltStateDAOBlock(t *testing.T) {
	api, processor := startReuseNode(t, true)
	// The fork order check rejects a later DAO block in this genesis, so set
	// it on the shared chain config before any block is built.
	config := api.eth.BlockChain().Config()
	config.DAOForkSupport, config.DAOForkBlock = true, big.NewInt(1)
	dao := buildDeposit(t, api, 1, true)
	insertDeposit(t, api, dao)
	require.Equal(t, 1, processor.calls)
	chooseDeposit(t, api, dao, 1)
	next := buildDeposit(t, api, 2, true)
	insertDeposit(t, api, next)
	require.Equal(t, 1, processor.calls)
	chooseDeposit(t, api, next, 2)
}

func TestReuseBuiltStateVerkleWithoutPrague(t *testing.T) {
	genesis := equalTimestampGenesis(true)
	child := genesis.Timestamp + 1
	genesis.Config.VerkleTime = &child
	genesis.Alloc[params.HistoryStorageAddress] = types.Account{Nonce: 1, Balance: new(big.Int), Code: params.HistoryStorageCode}
	requireReplayRootMismatch(t, genesis)
}

func TestReuseBuiltStateCanyonBeaconRoot(t *testing.T) {
	genesis := equalTimestampGenesis(true)
	child := genesis.Timestamp + 1
	cfg := genesis.Config
	cfg.CanyonTime, cfg.ShanghaiTime = &child, &child
	cfg.EcotoneTime, cfg.CancunTime = &child, &child
	cfg.FjordTime, cfg.GraniteTime, cfg.HoloceneTime = &child, &child, &child
	genesis.ExtraData = nil
	// Record the Canyon deployer's code size, which is nonzero only on replay.
	deployer := common.HexToAddress("0x13b0D85CcB8bf860b6b79AF3029fCA081AE9beF2")
	code := program.New().Push(deployer).Op(vm.EXTCODESIZE).Push(0).Op(vm.SSTORE, vm.STOP).Bytes()
	genesis.Alloc[params.BeaconRootsAddress] = types.Account{Nonce: 1, Balance: new(big.Int), Code: code}
	requireReplayRootMismatch(t, genesis)
}

func requireReplayRootMismatch(t *testing.T, genesis *core.Genesis) {
	t.Helper()
	api, processor := startReuseNodeWithGenesis(t, true, genesis)
	data := buildDeposit(t, api, 1, true)
	status, err := api.NewPayloadV3(t.Context(), *data, []common.Hash{}, &common.Hash{})
	require.NoError(t, err)
	require.Equal(t, 1, processor.calls)
	require.Equal(t, engine.INVALID, status.Status)
	require.NotNil(t, status.ValidationError)
	require.Contains(t, *status.ValidationError, "invalid merkle root")
}

func TestReuseBuiltStateFallback(t *testing.T) {
	for name, damage := range map[string]func(*core.BuiltState){
		"missing": func(b *core.BuiltState) { b.State = nil },
		"root":    func(b *core.BuiltState) { b.State.SetState(storageContract, common.Hash{}, common.Hash{9}) },
		"receipt": func(b *core.BuiltState) { b.Receipts[0].Status = types.ReceiptStatusFailed },
		"gas":     func(b *core.BuiltState) { b.Receipts[0].GasUsed++ },
	} {
		t.Run(name, func(t *testing.T) {
			api, processor := startReuseNode(t, true)
			data := buildDeposit(t, api, 1, true)
			built := api.localBlocks.takeBuiltState(data.BlockHash)
			require.NotNil(t, built)
			require.Nil(t, api.localBlocks.takeBuiltState(data.BlockHash))
			damage(built)
			chain := api.eth.BlockChain()
			block, err := engine.ExecutableDataToBlock(*data, []common.Hash{}, &common.Hash{}, nil, chain.Config())
			require.NoError(t, err)
			_, err = chain.InsertBlockWithBuiltState(t.Context(), block, false, built)
			require.NoError(t, err)
			require.Equal(t, 1, processor.calls)
			require.Equal(t, types.ReceiptStatusSuccessful, chooseDeposit(t, api, data, 1)[0].Status)
		})
	}
}
