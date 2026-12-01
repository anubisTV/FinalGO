package main

import (
	"reflect"
	"testing"
)

// ---------- generateRandomElements ----------

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int // ожидаемая длина результата
	}{
		{"zero size", 0, 0},
		{"negative size", -1, 0},
		{"negative size large", -1000, 0},
		{"one element", 1, 1},
		{"ten elements", 10, 10},
		{"hundred elements", 100, 100},
		{"thousand elements", 1000, 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)

			if len(got) != tt.want {
				t.Fatalf("generateRandomElements(%d) вернул слайс длиной %d, ожидалось %d",
					tt.size, len(got), tt.want)
			}

			// Проверяем, что все числа положительные.
			for i, v := range got {
				if v <= 0 {
					t.Errorf("generateRandomElements(%d)[%d] = %d, ожидалось положительное число",
						tt.size, i, v)
				}
			}
		})
	}
}

func TestGenerateRandomElements_NotEmptyForZero(t *testing.T) {
	got := generateRandomElements(0)
	if got == nil {
		t.Log("generateRandomElements(0) вернул nil — допустимо, но лучше пустой слайс")
	}
	if len(got) != 0 {
		t.Errorf("generateRandomElements(0) должен быть пустым, получено %d элементов", len(got))
	}
}

// ---------- maximum ----------

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"nil slice", nil, 0},
		{"empty slice", []int{}, 0},
		{"one element", []int{42}, 42},
		{"two elements ascending", []int{1, 2}, 2},
		{"two elements descending", []int{2, 1}, 2},
		{"all equal", []int{7, 7, 7, 7}, 7},
		{"max in middle", []int{1, 5, 9, 3, 2}, 9},
		{"max at start", []int{100, 2, 3}, 100},
		{"max at end", []int{1, 2, 100}, 100},
		{"all negative", []int{-5, -1, -10}, -1},
		{"mixed sign", []int{-5, 0, 5, -1}, 5},
		{"single zero", []int{0}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.want {
				t.Errorf("maximum(%v) = %d, ожидалось %d", tt.data, got, tt.want)
			}
		})
	}
}

// ---------- maxChunks ----------

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"nil slice", nil, 0},
		{"empty slice", []int{}, 0},
		{"one element", []int{5}, 5},
		{"fewer than chunks (3)", []int{1, 2, 3}, 3},
		{"fewer than chunks (7)", []int{1, 2, 3, 4, 5, 6, 7}, 7},
		{"exactly chunks (8)", []int{1, 2, 3, 4, 5, 6, 7, 8}, 8},
		{"exactly chunks max in middle", []int{1, 2, 100, 4, 5, 6, 7, 8}, 100},
		{"not divisible by chunks", []int{1, 9, 3, 7, 2, 8, 5, 6, 4, 10}, 10},
		{"not divisible, max in tail", []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 100}, 100},
		{"all equal", []int{5, 5, 5, 5, 5, 5, 5, 5, 5}, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)
			if got != tt.want {
				t.Errorf("maxChunks(%v) = %d, ожидалось %d", tt.data, got, tt.want)
			}
		})
	}
}

// maxChunks и maximum должны давать одинаковый результат на случайных данных.
func TestMaxChunks_MatchesMaximum(t *testing.T) {
	data := generateRandomElements(10_000)

	want := maximum(data)
	got := maxChunks(data)

	if got != want {
		t.Errorf("maxChunks и maximum дали разные результаты: %d != %d", got, want)
	}
}

// Проверка на слайсе, длина которого не делится на CHUNKS нацело.
func TestMaxChunks_NotDivisibleByChunks(t *testing.T) {
	size := CHUNKS*100 + 3 // заведомо не делится на CHUNKS
	data := generateRandomElements(size)
	data[size-1] = 999_999_999 // кладём максимум в "хвост"

	want := maximum(data)
	got := maxChunks(data)

	if got != want {
		t.Errorf("maxChunks пропустил элемент из хвоста: got %d, want %d", got, want)
	}
}

// ---------- вспомогательные проверки ----------

// Проверяем, что generateRandomElements не возвращает ссылку на один и тот же базовый массив
// (на случай, если реализация где-то переиспользует буфер).
func TestGenerateRandomElements_ReturnsNewSlice(t *testing.T) {
	a := generateRandomElements(10)
	b := generateRandomElements(10)

	if len(a) != len(b) {
		t.Fatalf("длины слайсов различаются: %d != %d", len(a), len(b))
	}

	// Слайсы не должны быть одним и тем же объектом.
	if len(a) > 0 && &a[0] == &b[0] {
		t.Error("generateRandomElements вернул ссылку на один и тот же базовый массив")
	}

	// Хотя бы одно значение должно отличаться (вероятность совпадения всех 10 крайне мала).
	if reflect.DeepEqual(a, b) {
		t.Log("предупреждение: два вызова generateRandomElements(10) вернули одинаковые слайсы — маловероятно, но возможно")
	}
}
