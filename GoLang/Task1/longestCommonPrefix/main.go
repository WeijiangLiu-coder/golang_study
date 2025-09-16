package longestCommonPrefix

func longestCommonPrefix(strs []string) string {
	prefix := strs[0]
	for _, str := range strs {
		if len(prefix) > len(str) {
			prefix = str
		}
	}
	for _, str := range strs {
		if len(prefix) == 0 {
			break
		}
		if str[:len(prefix)] == prefix {
			continue
		} else {
			for len(prefix) != 0 {
				prefix = prefix[:len(prefix)-1]
				if str[:len(prefix)] == prefix {
					break
				}
			}
		}
	}
	return prefix
}
