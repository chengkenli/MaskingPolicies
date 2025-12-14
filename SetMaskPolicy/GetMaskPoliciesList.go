/*
 *@author  chengkenli
 *@project MaskingPolicies
 *@package SetMaskPolicy
 *@file    GetMaskPoliciesList
 *@date    2025/12/12 10:57
 */

package SetMaskPolicy

import (
	"fmt"
	"github.com/fatih/color"
	"gorm.io/gorm"
	"regexp"
	"strings"
)

// MaskPoliciesList
// 展示policy信息
// @parm db数据库连接对象
// @result list
func MaskPoliciesList(db *gorm.DB) {
	var m []map[string]interface{}
	r := db.Raw("select * from default_catalog.sys.policy_references").Scan(&m)
	if r.Error != nil {
		fmt.Println(r.Error.Error())
		return
	}

	c := color.New(color.Bold)

	fmt.Println(fmt.Sprintf("%2s %-20s %-52s %-79s %s", "id",
		"POLICY_DATABASE",
		"POLICY_NAME",
		"REF_OBJECT_NAME",
		"USERNAME",
	))
	for i, m2 := range m {

		var mask []map[string]interface{}
		r := db.Raw(fmt.Sprintf("USE %s;SHOW CREATE MASKING POLICY %s", m2["POLICY_DATABASE"], m2["POLICY_NAME"])).Scan(&mask)
		if r.Error != nil {
			fmt.Println(r.Error.Error())
			continue
		}
		var create_policy string
		var usernames []string
		for _, m3 := range mask {
			create_policy = m3["Create Policy"].(string)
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

		var tag string
		if strings.Contains(create_policy, "NOT IN") {
			tag = "non-restrictive"
		} else {
			tag = "restrictive"
		}

		c = color.New(color.Bold)
		fmt.Println(fmt.Sprintf("%2d %-20s %-52s %-165s %s%s", i,
			m2["POLICY_DATABASE"],
			m2["POLICY_NAME"],
			fmt.Sprintf("%s.%s.%s.%s",
				c.Add(color.FgHiCyan).Sprint(m2["REF_CATALOG"]),
				c.Add(color.FgHiGreen).Sprint(m2["REF_DATABASE"]),
				c.Add(color.FgHiYellow).Sprint(m2["REF_OBJECT_NAME"]),
				c.Add(color.FgHiBlue).Sprint(m2["REF_COLUMN"])),
			c.Add(color.FgHiRed).Sprint(strings.Join(usernames, ",")),
			fmt.Sprintf("(%s)", tag),
		))
	}
	fmt.Println()

}
