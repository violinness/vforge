package mapper

import "fmt"

// MapListWith 使用指定实例批量转换切片。
// nil 与空切片都返回空切片，便于直接序列化为 []。
func MapListWith[D any, S any](m *Mapper, sources []S) ([]D, error) {
	result := make([]D, 0, len(sources))

	for index, source := range sources {
		item, err := MapWith[D, S](m, source)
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

// MapList 使用包级默认实例批量转换切片。
// nil 与空切片都返回空切片；元素为 nil 指针时按零值目标处理。
func MapList[D any, S any](sources []S) ([]D, error) {
	return MapListWith[D, S](defaultMapper.Load(), sources)
}
