/*
 *@author  chengkenli
 *@project MaskingPolicies
 *@package tools
 *@file    Object
 *@date    2025/12/12 10:50
 */

package tools

// StrInSlice 检查数组中是否存在某个元素
func StrInSlice(str string, list []string) bool {
	for _, v := range list {
		if v == str {
			return true
		}
	}
	return false
}

// RmSliceStr /*数组去重*/
func RmSliceStr(strs []string) []string {
	result := []string{}
	tempMap := map[string]byte{} // 存放不重复字符串
	for _, e := range strs {
		l := len(tempMap)
		tempMap[e] = 0
		if len(tempMap) != l { // 加入map后，map长度变化，则元素不重复
			result = append(result, e)
		}
	}
	return result
}

// RmInSlice 从数组中移除某个元素
func RmInSlice(slice []string, element string) []string {
	// 创建一个新的切片来保存结果
	result := make([]string, 0)
	// 遍历原切片，并将不等于element的元素添加到结果切片中
	for _, v := range slice {
		if v != element {
			result = append(result, v)
		}
	}
	return result
}

// RmEmpStrInPlace
// 删除数组中的空元素
func RmEmpStrInPlace(slice *[]string) []string {
	filtered := (*slice)[:0] // 复用原切片的底层数组
	for _, s := range *slice {
		if s != "" {
			filtered = append(filtered, s)
		}
	}
	return filtered
}
