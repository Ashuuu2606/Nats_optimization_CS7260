package server

import (
	"encoding/json"
	"os"
	"testing"
)

// TestCacheCalibrateRecord prints calibrateMatchCache's costs, for the cache
// switches set in the environment, as one JSON line on stdout, so that Part C
// (eval/matrix.sh) can record them next to its end-to-end results. It runs
// only when NATS_SLC_CALIBRATE_RECORD=1.
func TestCacheCalibrateRecord(t *testing.T) {
	if os.Getenv("NATS_SLC_CALIBRATE_RECORD") != "1" {
		t.Skip("set NATS_SLC_CALIBRATE_RECORD=1 to record calibration costs")
	}
	costs := calibrateMatchCache()
	names := map[matchCacheMode]string{
		matchCacheOff: "Off", matchCacheOnScan: "OnScan", matchCacheOnDense: "OnDense", matchCacheOnTrie: "OnTrie",
	}
	out := map[string]matchCacheModeCosts{}
	for mode, c := range costs {
		out[names[matchCacheMode(mode)]] = c
	}
	b, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout.Write(append(b, '\n'))
}
