package main

import "testing"

func Sum(a int, b int) int{
    return a + b
}

func TestSum(t *testing.T) {
        cases := []struct {
            name string
            values []int
            want int
        }{
            {
                name: "positive values",
                values: []int{1, 2},
                want: 3,
            },
            {
                name: "mixed values",
                values: []int{-1, 2},
                want: 1,
            },
            {
                name: "negative values",
                values: []int{-1, -2},
                want: -3,
            },
            {
                name: "zero values",
                values: []int{-1, 0},
                want: -1,
            },
        }
        for _, tc := range cases {
            tc := tc
            t.Run(tc.name, func(t *testing.T) {
                got := Sum(tc.values[0], tc.values[1])
                if got != tc.want {
                        t.Errorf("Sum(%v) = %v; want %v", tc.values, got, tc.want)
                }
            })
        }
}