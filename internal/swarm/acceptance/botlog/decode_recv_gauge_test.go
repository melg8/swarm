// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package botlog_test

import (
    "strings"
    "testing"
)

// TestRecvDecodeSetupGauge pins the 0x85 decoder: the cyan water breath
// start and clear and the red bow cycle render their color and values.
func TestRecvDecodeSetupGauge(t *testing.T) {
    cases := []struct {
        name    string
        color   int32
        current int32
        max     int32
        want    string
    }{
        {
            name: "cyan breath start", color: 2,
            current: 60000, max: 60000,
            want: "gauge cyan 60000/60000",
        },
        {
            name: "cyan breath clear", color: 2,
            current: 0, max: 0,
            want: "gauge cyan 0/0",
        },
        {
            name: "red bow cycle", color: 1,
            current: 2965, max: 2965,
            want: "gauge red 2965/2965",
        },
        {
            name: "blue cast", color: 0,
            current: 400, max: 400,
            want: "gauge blue 400/400",
        },
        {
            name: "unknown color", color: 9,
            current: 1, max: 1,
            want: "gauge color9 1/1",
        },
    }
    for _, tc := range cases {
        t.Run(tc.name, func(t *testing.T) {
            data := []byte{0x85}
            data = appendInt32(data, tc.color)
            data = appendInt32(data, tc.current)
            data = appendInt32(data, tc.max)

            body := recvLinesOf(t, data)
            if !strings.Contains(body, tc.want) {
                t.Errorf("the gauge line misses %q: %s", tc.want, body)
            }
        })
    }

    t.Run("truncated payload", func(t *testing.T) {
        body := recvLinesOf(t, []byte{0x85, 2, 0})
        if !strings.Contains(body, "setup gauge") {
            t.Errorf("the short gauge line is wrong: %s", body)
        }
    })
}
