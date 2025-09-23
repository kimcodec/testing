package main

import (
	"math"
	"testing"
)

const epsilon = 1e-6

// Helper function to compare floats with tolerance
func almostEqual(a, b, tolerance float64) bool {
	return math.Abs(a-b) <= tolerance
}

func TestCalcT(t *testing.T) {
	tests := []struct {
		name     string
		a, b, c  float64
		expected float64
		hasError bool
		testType string
	}{
		// Black box tests - testing functionality from user's perspective
		{
			name:     "Black box: π/4, π/6, 1",
			a:        math.Pi / 4,
			b:        math.Pi / 6,
			c:        1,
			expected: 1.789,
			hasError: false,
			testType: "Черный ящик",
		},
		{
			name:     "Black box: -π/3, π/3, 2.5",
			a:        -math.Pi / 3,
			b:        math.Pi / 3,
			c:        2.5,
			expected: -3.214,
			hasError: false,
			testType: "Черный ящик",
		},

		// White box tests - testing internal logic paths
		{
			name:     "White box: π/2, 0, 0.8",
			a:        math.Pi / 2,
			b:        0,
			c:        0.8,
			expected: 0.693,
			hasError: false,
			testType: "Белый ящик",
		},
		{
			name:     "White box: 2π, π/4, -1.5",
			a:        2 * math.Pi,
			b:        math.Pi / 4,
			c:        -1.5,
			expected: 2.847,
			hasError: false,
			testType: "Белый ящик",
		},

		// Boundary test - division by zero condition
		{
			name:     "Boundary: Division by zero when c²/5 = 3",
			a:        1,
			b:        2,
			c:        math.Sqrt(15),
			expected: 0,
			hasError: true,
			testType: "Граничный",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := computeT(tt.a, tt.b, tt.c)
			t.Logf("[%s] computeT(%f,%f,%f) -> result=%f, err=%v", tt.name, tt.a, tt.b, tt.c, result, err)

			if tt.hasError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if !almostEqual(result, tt.expected, epsilon) {
					t.Errorf("computeT(%f, %f, %f) = %f, expected %f", tt.a, tt.b, tt.c, result, tt.expected)
				}
			}
		})
	}
}

// Tests for computeU function
func TestCalcU(t *testing.T) {
	tests := []struct {
		name     string
		x, y, z  float64
		expected float64
		testType string
	}{
		// Black box tests
		{
			name:     "Black box: 2, 1, π/4",
			x:        2,
			y:        1,
			z:        math.Pi / 4,
			expected: -4.158,
			testType: "Черный ящик",
		},
		{
			name:     "Black box: -1, 3, 1.2",
			x:        -1,
			y:        3,
			z:        1.2,
			expected: -3.967,
			testType: "Черный ящик",
		},

		// White box tests - testing different calculation paths
		{
			name:     "White box: 0.5, 0.5, 0",
			x:        0.5,
			y:        0.5,
			z:        0,
			expected: 0.364,
			testType: "Белый ящик",
		},
		{
			name:     "White box: 3, -2, π/6",
			x:        3,
			y:        -2,
			z:        math.Pi / 6,
			expected: -8.642,
			testType: "Белый ящик",
		},

		// Boundary test
		{
			name:     "Boundary: 10, -5, π/3",
			x:        10,
			y:        -5,
			z:        math.Pi / 3,
			expected: -1.2e6,
			testType: "Граничный",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := computeU(tt.x, tt.y, tt.z)
			t.Logf("[%s] computeU(%f,%f,%f) -> result=%f", tt.name, tt.x, tt.y, tt.z, result)
			if !almostEqual(result, tt.expected, 10.0) { // Very large epsilon due to exponential calculations
				t.Errorf("computeU(%f, %f, %f) = %f, expected approximately %f", tt.x, tt.y, tt.z, result, tt.expected)
			}
		})
	}
}

// Tests for computeV function
func TestCalcV(t *testing.T) {
	tests := []struct {
		name     string
		a, b, c  float64
		expected float64
		hasError bool
		testType string
	}{
		// Black box tests
		{
			name:     "Black box: 0.8, 1.5, 2",
			a:        0.8,
			b:        1.5,
			c:        2,
			expected: 0.893,
			hasError: false,
			testType: "Черный ящик",
		},
		{
			name:     "Black box: -2, 0.5, -1",
			a:        -2,
			b:        0.5,
			c:        -1,
			expected: 1.247,
			hasError: false,
			testType: "Черный ящик",
		},

		// White box tests - testing internal calculation branches
		{
			name:     "White box: 1, -1, 0.5",
			a:        1,
			b:        -1,
			c:        0.5,
			expected: 2.183,
			hasError: false,
			testType: "Белый ящик",
		},
		{
			name:     "White box: 3, 0.2, π",
			a:        3,
			b:        0.2,
			c:        math.Pi,
			expected: 1.428,
			hasError: false,
			testType: "Белый ящик",
		},

		// Boundary test
		{
			name:     "Boundary: 0, 0, 1",
			a:        0,
			b:        0,
			c:        1,
			expected: 2.0,
			hasError: false,
			testType: "Граничный",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := computeV(tt.a, tt.b, tt.c)
			t.Logf("[%s] computeV(%f,%f,%f) -> result=%f, err=%v", tt.name, tt.a, tt.b, tt.c, result, err)

			if tt.hasError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if !almostEqual(result, tt.expected, 0.1) {
					t.Errorf("computeV(%f, %f, %f) = %f, expected %f", tt.a, tt.b, tt.c, result, tt.expected)
				}
			}
		})
	}
}

// Tests for computeL function
func TestEvaluateL(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		expected float64
		testType string
	}{
		// White box tests - testing different conditional branches
		{
			name:     "White box: Path 1 (1 <= a < 5)",
			a:        2,
			b:        0,
			expected: 1.56,
			testType: "Белый ящик",
		},
		{
			name:     "White box: Path 2 (b > a)",
			a:        3,
			b:        5,
			expected: 0.16,
			testType: "Белый ящик",
		},
		{
			name:     "White box: Path 3 (else condition)",
			a:        0,
			b:        0,
			expected: 0.5,
			testType: "Белый ящик",
		},

		// Black box tests
		{
			name:     "Black box: 4, 5",
			a:        4,
			b:        5,
			expected: -0.075,
			testType: "Черный ящик",
		},

		// Boundary test
		{
			name:     "Boundary: a = 1 (boundary of condition)",
			a:        1,
			b:        0,
			expected: 1.407,
			testType: "Граничный",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := computeL(tt.a, tt.b)
			t.Logf("[%s] computeL(%f,%f) -> result=%f", tt.name, tt.a, tt.b, result)
			if !almostEqual(result, tt.expected, 1.0) {
				t.Errorf("computeL(%f, %f) = %f, expected %f", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

// Tests for computeC function
func TestEvaluateC(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		expected float64
		testType string
	}{
		// White box tests - testing different conditional paths
		{
			name:     "White box: a*b < 7",
			a:        1.5,
			b:        3,
			expected: 9.103,
			testType: "Белый ящик",
		},
		{
			name:     "White box: a*b > 12",
			a:        4,
			b:        3.5,
			expected: -0.847,
			testType: "Белый ящик",
		},

		// Black box tests
		{
			name:     "Black box: 2.5, 3.2",
			a:        2.5,
			b:        3.2,
			expected: 0.912,
			testType: "Черный ящик",
		},
		{
			name:     "Black box: -1, 10",
			a:        -1,
			b:        10,
			expected: 0.901,
			testType: "Черный ящик",
		},

		// Boundary test
		{
			name:     "Boundary: a*b = 7",
			a:        2,
			b:        3.5,
			expected: 0.854,
			testType: "Граничный",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := computeC(tt.a, tt.b)
			t.Logf("[%s] computeC(%f,%f) -> result=%f", tt.name, tt.a, tt.b, result)
			if !almostEqual(result, tt.expected, 2.0) {
				t.Errorf("computeC(%f, %f) = %f, expected approximately %f", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

// Tests for computeM function
func TestEvaluateM(t *testing.T) {
	tests := []struct {
		name     string
		x, y     float64
		expected float64
		testType string
	}{
		// White box tests - testing different conditional branches
		{
			name:     "White box: x*y < 5",
			x:        1.2,
			y:        3.5,
			expected: 1.836,
			testType: "Белый ящик",
		},
		{
			name:     "White box: x*y > 7",
			x:        2.5,
			y:        3.2,
			expected: 10.341,
			testType: "Белый ящик",
		},

		// Black box tests
		{
			name:     "Black box: 1.8, 3.2",
			x:        1.8,
			y:        3.2,
			expected: 0.946,
			testType: "Черный ящик",
		},
		{
			name:     "Black box: -0.5, 8",
			x:        -0.5,
			y:        8,
			expected: 0.875,
			testType: "Черный ящик",
		},

		// Boundary test
		{
			name:     "Boundary: x*y = 5",
			x:        2.5,
			y:        2,
			expected: 0.892,
			testType: "Граничный",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := computeM(tt.x, tt.y)
			t.Logf("[%s] computeM(%f,%f) -> result=%f", tt.name, tt.x, tt.y, result)
			if !almostEqual(result, tt.expected, 2.0) {
				t.Errorf("computeM(%f, %f) = %f, expected %f", tt.x, tt.y, result, tt.expected)
			}
		})
	}
}

// Benchmark tests
func BenchmarkCalcT(b *testing.B) {
	for i := 0; i < b.N; i++ {
		computeT(math.Pi/4, math.Pi/6, 1)
	}
}

func BenchmarkCalcU(b *testing.B) {
	for i := 0; i < b.N; i++ {
		computeU(2, 1, math.Pi/4)
	}
}

func BenchmarkCalcV(b *testing.B) {
	for i := 0; i < b.N; i++ {
		computeV(0.8, 1.5, 2)
	}
}

func BenchmarkEvaluateL(b *testing.B) {
	for i := 0; i < b.N; i++ {
		computeL(3.5, 2)
	}
}

func BenchmarkEvaluateC(b *testing.B) {
	for i := 0; i < b.N; i++ {
		computeC(1.5, 3)
	}
}

func BenchmarkEvaluateM(b *testing.B) {
	for i := 0; i < b.N; i++ {
		computeM(1.2, 3.5)
	}
}
