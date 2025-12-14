/*
 *@author  chengkenli
 *@project StarRocksDict
 *@package SetMaskPolicy
 *@file    SetMaskPolicyBody
 *@date    2025/12/5 13:40
 */

package SetMaskPolicy

import (
	"MaskingPolicies/util"
	"fmt"
	"gorm.io/gorm"
	"regexp"
	"strings"
)

// 获取policy数据
// @parm db数据库连接对象
// @result []maskPolicy
func maskPolicyData(db *gorm.DB) []maskPolicy {
	var m []map[string]interface{}
	r := db.Raw("select * from default_catalog.sys.policy_references").Scan(&m)
	if r.Error != nil {
		util.Loggrs.Error(r.Error.Error())
		return nil
	}
	var item []maskPolicy
	for _, m2 := range m {
		var mask []map[string]interface{}
		r := db.Raw(fmt.Sprintf("USE %s;SHOW CREATE MASKING POLICY %s", m2["POLICY_DATABASE"], m2["POLICY_NAME"])).Scan(&mask)
		if r.Error != nil {
			util.Loggrs.Error(r.Error.Error())
			continue
		}
		var usernames []string
		var stmt string
		for _, m3 := range mask {
			stmt = m3["Create Policy"].(string)
			matches := regexp.MustCompile(`\\'([^\\']+)\\'@\\'%\\'`).FindAllStringSubmatch(m3["Create Policy"].(string), -1)
			for _, match := range matches {
				if len(match) > 1 {
					usernames = append(usernames, match[1])
				}
			}
			// 方法2：精确匹配IN列表（更健壮）
			match2 := regexp.MustCompile(`IN\s*\(([^)]+)\)`).FindStringSubmatch(m3["Create Policy"].(string))
			if len(match2) > 1 {
				// 提取括号内的内容并分割
				for _, user := range strings.Split(match2[1], ",") {
					// 去除空格和单引号
					cleanUser := strings.Trim(strings.TrimSpace(user), "'")
					usernames = append(usernames, cleanUser)
				}
			}
		}
		item = append(item, maskPolicy{
			POLICY_DATABASE: m2["POLICY_DATABASE"].(string),
			POLICY_NAME:     m2["POLICY_NAME"].(string),
			POLICY_TYPE:     m2["POLICY_TYPE"].(string),
			REF_CATALOG:     m2["REF_CATALOG"].(string),
			REF_DATABASE:    m2["REF_DATABASE"].(string),
			REF_OBJECT_NAME: m2["REF_OBJECT_NAME"].(string),
			REF_COLUMN:      m2["REF_COLUMN"].(string),
			Username:        usernames,
			Stmt:            stmt,
		})
	}
	return item
}
