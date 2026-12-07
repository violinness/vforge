package mapper

import "fmt"

// MapList 批量转换切片。
// nil 切片返回 nil；空切片返回空切片。
// 元素为 nil 指针时按零值目标处理。
func MapList[D any, S any](sources []S) ([]D, error) {
	if sources == nil {
		return nil, nil
	}

	result := make([]D, 0, len(sources))

	for index, source := range sources {
		item, err := Map[D, S](source)
		if err != nil {
			return nil, fmt.Errorf(
				"mapper: map list index %d: %w",
				index,
				err,
			)
		}

		result = append(result, item)
	}

	return result, nil
}
