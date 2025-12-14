/*
 *@author  chengkenli
 *@project StarRocksDict
 *@package SetMaskPolicy
 *@file    SetMaskPolicyDecrypt
 *@date    2025/12/5 13:37
 */

package SetMaskPolicy

import (
	"MaskingPolicies/tools"
	"MaskingPolicies/util"
	"fmt"
	"gorm.io/gorm"
	"strings"
)

// 撤销用户policy字段加密权限
// @parm db数据库连接对象
func maskPolicyDecrypt(db *gorm.DB, e PolicyJson, fields []string, client string) {
	data := maskPolicyData(db)

	// 获取整个已存在的policy数据，并晒出对应的catalog.database.tablename.column
	var oldColKey, oldSchemaKey []string
	for _, item := range data {
		oldSchemaKey = append(oldSchemaKey, fmt.Sprintf("%s.%s.%s", item.REF_CATALOG, item.REF_DATABASE, item.REF_OBJECT_NAME))
		oldColKey = append(oldColKey, fmt.Sprintf("%s.%s.%s.%s", item.REF_CATALOG, item.REF_DATABASE, item.REF_OBJECT_NAME, item.REF_COLUMN))
	}

	for _, tablename := range strings.Split(e.Table, ",") {
		for _, column := range strings.Split(e.Columns, ",") {
			col := fmt.Sprintf("%s.%s", tablename, column)
			item := getpolicyitem(data, col)
			if tools.StrInSlice(col, oldColKey) {
				for _, user := range strings.Split(e.User, ",") {
					if tools.StrInSlice(user, item.Username) {
						// 找到已有的配置进行update
						maskPolicyExec(db, item, "remove", e, fields)
					} else {
						maskPolicyExec(db, item, "add", e, fields)
					}
				}
			}
		}
	}

	util.Loggrs.Info(client, "Task Decrypt ->: Finished")
}
