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
	"flag"
	"reflect"
	"testing"

	"github.com/ethereum/go-ethereum/eth/ethconfig"
	"github.com/urfave/cli/v2"
)

func TestFeeFloorFlags(t *testing.T) {
	for _, tc := range []struct {
		args  []string
		pool  uint64
		miner int64
		gpo   int64
	}{
		{nil, 1, 1, 1_000_000},
		{[]string{"--txpool.pricelimit", "0", "--miner.gasprice", "0", "--gpo.minsuggestedpriorityfee", "0"}, 0, 0, 0},
	} {
		set := flag.NewFlagSet("fees", flag.ContinueOnError)
		pool, miner, gpo := *TxPoolPriceLimitFlag, *MinerGasPriceFlag, *GpoMinSuggestedPriorityFeeFlag
		for _, f := range []cli.Flag{&pool, &miner, &gpo} {
			if err := f.Apply(set); err != nil {
				t.Fatal(err)
			}
		}
		if err := set.Parse(tc.args); err != nil {
			t.Fatal(err)
		}
		ctx := cli.NewContext(cli.NewApp(), set, nil)
		cfg := ethconfig.Defaults
		setTxPool(ctx, &cfg.TxPool)
		setMiner(ctx, &cfg.Miner)
		setGPO(ctx, &cfg.GPO)
		if cfg.TxPool.PriceLimit != tc.pool || cfg.Miner.GasPrice.Int64() != tc.miner || cfg.GPO.MinSuggestedPriorityFee.Int64() != tc.gpo {
			t.Errorf("args %v: got pool %d, miner %v, GPO %v", tc.args, cfg.TxPool.PriceLimit, cfg.Miner.GasPrice, cfg.GPO.MinSuggestedPriorityFee)
		}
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
