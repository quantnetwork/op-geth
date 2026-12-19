// Copyright 2019 The go-ethereum Authors
// This file is part of go-ethereum.
//
// go-ethereum is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// go-ethereum is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with go-ethereum. If not, see <http://www.gnu.org/licenses/>.

// Package utils contains internal helper functions for go-ethereum commands.
package utils

import (
	"math/big"
	"os"
	"reflect"
	"testing"

	"github.com/ethereum/go-ethereum/eth/ethconfig"
	"github.com/ethereum/go-ethereum/internal/flags"
	"github.com/urfave/cli/v2"
)

func TestFeeFloorFlags(t *testing.T) {
	for _, tc := range []struct {
		name  string
		env   string
		args  []string
		pool  uint64
		miner int64
		gpo   int64
	}{
		{"defaults", "", nil, 1, 1, 1_000_000},
		{"miner env", "100", nil, 1, 100, 1_000_000},
		{"zero miner env", "0", nil, 1, 0, 1_000_000},
		{"cli overrides env", "100", []string{"--miner.gasprice", "42"}, 1, 42, 1_000_000},
		{"zero overrides env", "100", []string{"--miner.gasprice", "0"}, 1, 0, 1_000_000},
		{"pool only", "", []string{"--txpool.pricelimit", "0"}, 0, 1, 1_000_000},
		{"miner only", "", []string{"--miner.gasprice", "0"}, 1, 0, 1_000_000},
		{"gpo only", "", []string{"--gpo.minsuggestedpriorityfee", "0"}, 1, 1, 0},
		{"all zero", "", []string{"--txpool.pricelimit", "0", "--miner.gasprice", "0", "--gpo.minsuggestedpriorityfee", "0"}, 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GETH_MINER_GASPRICE", tc.env)
			if tc.env == "" {
				if err := os.Unsetenv("GETH_MINER_GASPRICE"); err != nil {
					t.Fatal(err)
				}
			}
			pool, miner, gpo := *TxPoolPriceLimitFlag, *MinerGasPriceFlag, *GpoMinSuggestedPriorityFeeFlag
			defaultPrice := new(big.Int).Set(miner.Value)
			miner.Value = defaultPrice
			app := cli.NewApp()
			app.Flags = []cli.Flag{&pool, &miner, &gpo}
			flags.AutoEnvVars([]cli.Flag{&miner}, "GETH")
			app.Action = func(ctx *cli.Context) error {
				cfg := ethconfig.Defaults
				setTxPool(ctx, &cfg.TxPool)
				setMiner(ctx, &cfg.Miner)
				setGPO(ctx, &cfg.GPO)
				if cfg.TxPool.PriceLimit != tc.pool || cfg.Miner.GasPrice.Int64() != tc.miner || cfg.GPO.MinSuggestedPriorityFee.Int64() != tc.gpo {
					t.Errorf("got pool %d, miner %v, GPO %v, want %d, %d, %d", cfg.TxPool.PriceLimit, cfg.Miner.GasPrice, cfg.GPO.MinSuggestedPriorityFee, tc.pool, tc.miner, tc.gpo)
				}
				return nil
			}
			if err := app.Run(append([]string{"geth"}, tc.args...)); err != nil {
				t.Fatal(err)
			}
			if defaultPrice.Int64() != 1 {
				t.Errorf("miner flag mutated shared default to %v", defaultPrice)
			}
		})
	}
}

func Test_SplitTagsFlag(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args string
		want map[string]string
	}{
		{
			"2 tags case",
			"host=localhost,bzzkey=123",
			map[string]string{
				"host":   "localhost",
				"bzzkey": "123",
			},
		},
		{
			"1 tag case",
			"host=localhost123",
			map[string]string{
				"host": "localhost123",
			},
		},
		{
			"empty case",
			"",
			map[string]string{},
		},
		{
			"garbage",
			"smth=smthelse=123",
			map[string]string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := SplitTagsFlag(tt.args); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("splitTagsFlag() = %v, want %v", got, tt.want)
			}
		})
	}
}
