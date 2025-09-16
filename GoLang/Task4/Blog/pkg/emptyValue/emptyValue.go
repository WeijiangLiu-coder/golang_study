package emptyValue

// RemoveEmptyFields 移除map中值为空的字段
func RemoveEmptyFields(m map[string]interface{}) map[string]interface{} {
	// 创建新map存储非空字段（避免修改原map）
	result := make(map[string]interface{})

	for key, value := range m {
		// 判断值是否为空（需根据实际类型扩展判断逻辑）
		if !IsEmptyValue(value) {
			result[key] = value
		}
	}

	return result
}

// IsEmptyValue 判断值是否为空
func IsEmptyValue(v interface{}) bool {
	switch v := v.(type) {
	case string:
		return v == "" // 字符串为空
	case int, int8, int16, int32, int64:
		return v == 0 // 整数为0（根据需求决定是否算空）
	case float32, float64:
		return v == 0 // 浮点数为0（根据需求决定是否算空）
	case nil:
		return true // nil值
	default:
		// 其他类型默认不算空（可根据需要扩展）
		return false
	}
}
