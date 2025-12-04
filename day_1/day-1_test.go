package main

import (
	"testing"
)

func TestMoveRight(t *testing.T) {
	tests := []struct {
		name       string
		pos        int
		steps      int
		wantPos    int
		wantPasses int
	}{
		{
			name:       "simple move",
			pos:        10,
			steps:      5,
			wantPos:    15,
			wantPasses: 0,
		},
		{
			name:       "wrap once",
			pos:        95,
			steps:      10,
			wantPos:    5,
			wantPasses: 1,
		},
		{
			name:       "large move multiple wraps",
			pos:        1,
			steps:      499,
			wantPos:    0,
			wantPasses: 5, // because (1 + 499) / 100 = 5
		},
		{
			name:       "exact boundary",
			pos:        0,
			steps:      200,
			wantPos:    0,
			wantPasses: 2,
		},
		{
			name:       "right wrap at boundary",
			pos:        99,
			steps:      1,
			wantPos:    0,
			wantPasses: 1,
		},
		{
			name:       "right multiple wraps",
			pos:        60,
			steps:      140,
			wantPos:    0,
			wantPasses: 2,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotPos, gotPasses := MoveRight(tc.pos, tc.steps)

			if gotPos != tc.wantPos {
				t.Errorf("MoveRight(%d, %d) position = %d; want %d",
					tc.pos, tc.steps, gotPos, tc.wantPos)
			}

			if gotPasses != tc.wantPasses {
				t.Errorf("MoveRight(%d, %d) passes = %d; want %d",
					tc.pos, tc.steps, gotPasses, tc.wantPasses)
			}
		})
	}
}

func TestMoveLeft(t *testing.T) {
	tests := []struct {
		name       string
		pos        int
		steps      int
		wantPos    int
		wantPasses int
	}{
		{
			name:       "simple move",
			pos:        10,
			steps:      5,
			wantPos:    5,
			wantPasses: 0,
		},
		{
			name:       "wrap once",
			pos:        5,
			steps:      10,
			wantPos:    95,
			wantPasses: 1,
		},
		{
			name:       "ends at 0",
			pos:        5,
			steps:      5,
			wantPos:    0,
			wantPasses: 1,
		},
		{
			name:       "large move multiple wraps starting at 0",
			pos:        0,
			steps:      499,
			wantPos:    1,
			wantPasses: 4,
		},
		{
			name:       "large move multiple wraps starting at 0 (222)",
			pos:        0,
			steps:      222,
			wantPos:    78,
			wantPasses: 2,
		},
		{
			name:       "exact boundary starting at 0",
			pos:        0,
			steps:      200,
			wantPos:    0,
			wantPasses: 2,
		},
		{
			name:       "three wraps from mid dial",
			pos:        50,
			steps:      250,
			wantPos:    0,
			wantPasses: 3,
		},
		{
			name:       "two wraps from high position",
			pos:        75,
			steps:      175,
			wantPos:    0,
			wantPasses: 2,
		},
		{
			name:       "wrap and stop away from zero",
			pos:        80,
			steps:      140,
			wantPos:    40,
			wantPasses: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotPos, gotPasses := MoveLeft(tc.pos, tc.steps)

			if gotPos != tc.wantPos {
				t.Errorf("MoveLeft(%d, %d) position = %d; want %d",
					tc.pos, tc.steps, gotPos, tc.wantPos)
			}

			if gotPasses != tc.wantPasses {
				t.Errorf("MoveLeft(%d, %d) passes = %d; want %d",
					tc.pos, tc.steps, gotPasses, tc.wantPasses)
			}
		})
	}
}
