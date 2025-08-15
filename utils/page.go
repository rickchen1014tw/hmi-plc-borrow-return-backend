package utils

import "math"

type Page struct {
	// 表示當前在哪一頁
	Page int `json:"page"`
	// 每頁的記錄數目
	Size int `json:"size"`
	// 總記錄數
	Total int
}

func (page *Page) GetPage() int {
	// 最大頁數
	max := int(math.Ceil(float64(page.Total) / float64(page.Size)))
	// 當前頁大於最大頁數的話，則取最大值
	if page.Page > max {
		page.Page = max
	}
	return page.Page
}

// 讀取數據的起始位置
func (page *Page) GetStart() int {
	return (page.Page - 1) * page.Size
}
