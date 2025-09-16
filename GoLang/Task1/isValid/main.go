package main

import "fmt"

//给定一个只包括 '('，')'，'{'，'}'，'['，']' 的字符串 s ，判断字符串是否有效。
//有效字符串需满足：
//左括号必须用相同类型的右括号闭合。
//左括号必须以正确的顺序闭合。
//每个右括号都有一个对应的相同类型的左括号。

// 字符串拼接会频繁触发内存分配（每次拼接都可能创建新字符串），导致更多的内存碎片和垃圾回收压力。
func isValid(s string) bool {
	if len(s) == 0 || len(s)%2 == 1 {
		return false
	}
	strMap := make(map[string]string, 3)
	strMap["("] = ")"
	strMap["["] = "]"
	strMap["{"] = "}"
	except := ""
	for _, item := range s {
		if strMap[string(item)] != "" {
			except += string(item) // (
		} else {
			if except == "" {
				return false
			} else {
				endStr := except[len(except)-1:]
				except = except[0 : len(except)-1]
				if strMap[endStr] != string(item) {
					return false
				}
			}
		}
	}
	if except == "" {
		return true
	}
	return false
}
func isValidPro(s string) bool {
	if len(s) == 0 || len(s)%2 == 1 {
		return false
	}
	var strSlice = make([]string, 0)
	strMap := map[string]string{
		"(": ")",
		"[": "]",
		"{": "}",
	}
	for _, item := range s {
		switch string(item) {
		case "(", "[", "{":
			strSlice = append(strSlice, strMap[string(item)])
		case ")", "]", "}":
			if len(strSlice) == 0 {
				return false
			}
			endStr := strSlice[len(strSlice)-1]
			strSlice = strSlice[:len(strSlice)-1]
			if endStr != string(item) {
				return false
			}
		default:
			return false
		}
	}
	return len(strSlice) == 0
}
func main() {
	fmt.Println(isValid("([])"))
}
