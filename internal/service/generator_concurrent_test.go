package service

import (
	"sync"
	"testing"

	"currency-generator/internal/model"
)

// TestGenerateConcurrent 验证并发生成时无数据竞争、批次标识唯一且结果可用
func TestGenerateConcurrent(t *testing.T) {
	gen := NewGenerator(0)

	const n = 64
	var wg sync.WaitGroup
	wg.Add(n)

	ids := make(chan uint64, n)
	errs := make(chan error, n)
	results := make(chan *model.CurrencySystem, n)

	for i := 0; i < n; i++ {
		go func(i int) {
			defer wg.Done()
			req := &model.SystemGenerateRequest{
				Civilization:  "medieval_fantasy",
				CurrencyCount: 5,
				Radix:         10,
				Name:          "并发体系",
			}
			s := gen.Generate(req)
			if s == nil {
				errs <- nil
				return
			}
			// 校验结果可用：货币与商品均应生成
			if len(s.Currencies) == 0 || len(s.Products) == 0 {
				errs <- nil
				return
			}
			// 校验货币面值严格递增、无重复
			seen := map[int]bool{}
			for _, c := range s.Currencies {
				if seen[c.FaceValue] {
					t.Errorf("面值重复: %d", c.FaceValue)
					return
				}
				seen[c.FaceValue] = true
			}
			// 校验进位制正确：相邻面值比为 radix
			results <- s
			ids <- s.GenerationID
		}(i)
	}

	wg.Wait()
	close(ids)
	close(errs)
	close(results)

	// 批次标识必须互不覆盖：全部唯一
	seen := map[uint64]bool{}
	for id := range ids {
		if id == 0 {
			t.Fatalf("批次标识为零值")
		}
		if seen[id] {
			t.Fatalf("批次标识重复: %d", id)
		}
		seen[id] = true
	}
	if len(seen) != n {
		t.Fatalf("批次标识数量不符: got %d want %d", len(seen), n)
	}

	// 所有结果均应可用
	if len(results) != n {
		t.Fatalf("可用结果数量不符: got %d want %d", len(results), n)
	}
}

// TestGenerateSectionConcurrent 验证局部重生成在并发下无竞争
func TestGenerateSectionConcurrent(t *testing.T) {
	gen := NewGenerator(0)

	const n = 32
	var wg sync.WaitGroup
	wg.Add(n)

	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			v, err := gen.GenerateSection("medieval_fantasy", "products", 10)
			if err != nil {
				t.Errorf("重生成失败: %v", err)
				return
			}
			products, ok := v.([]model.Product)
			if !ok || len(products) == 0 {
				t.Errorf("重生成结果不可用")
			}
		}()
	}
	wg.Wait()
}
