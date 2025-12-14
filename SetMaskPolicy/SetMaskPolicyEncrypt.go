/*
 *@author  chengkenli
 *@project StarRocksDict
 *@package SetMaskPolicy
 *@file    SetMaskPolicyEncrypt
 *@date    2025/12/5 13:36
 */

package SetMaskPolicy

import (
	"MaskingPolicies/tools"
	"MaskingPolicies/util"
	"fmt"
	"gorm.io/gorm"
	"strings"
)

// 授予用户policy字段加密权限
// @parm db数据库连接对象
// @parm PolicyJson{}
// @parm fields
// @parm client ip
func maskPolicyEncrypt(db *gorm.DB, e PolicyJson, fields []string, client string) {
	data := maskPolicyData(db)

	// 获取整个已存在的policy数据，并晒出对应的catalog.database.tablename.column
	var oldColKey, oldSchemaKey []string
	for _, item := range data {
		oldSchemaKey = append(oldSchemaKey, fmt.Sprintf("%s.%s.%s", item.REF_CATALOG, item.REF_DATABASE, item.REF_OBJECT_NAME))
		oldColKey = append(oldColKey, fmt.Sprintf("%s.%s.%s.%s", item.REF_CATALOG, item.REF_DATABASE, item.REF_OBJECT_NAME, item.REF_COLUMN))
	}

	// 主体
	for _, tablename := range strings.Split(e.Table, ",") {
		for _, column := range strings.Split(e.Columns, ",") {
			col := fmt.Sprintf("%s.%s", tablename, column)
			item := getpolicyitem(data, col)
			if tools.StrInSlice(col, oldColKey) {
				for _, user := range strings.Split(e.User, ",") {
					if tools.StrInSlice(user, item.Username) {
						// 如果现有的配置和设想的配置不一样，是不是要发起重置?
						if !envInstance(e, item) {
							util.Loggrs.Info(client, "Task Encrypt ->: ", fmt.Sprintf("[%s].[%s] reset policy", user, column))
							// body...
							// 先删除当前的policy
							err := maskPolicyDelOne(db, item)
							if err != nil {
								continue
							}
							// 再创建一个新的policy
							err = maskPolicyInstanceOne(db, e, col, fields)
							if err != nil {
								continue
							}
						}
						util.Loggrs.Info(client, "Task Encrypt ->: ", fmt.Sprintf("[%s].[%s] already exists policy", user, column))
					} else {
						maskPolicyExec(db, item, "add", e, fields)
					}
				}
			} else {
				err := maskPolicyInstanceOne(db, e, col, fields)
				if err != nil {
					util.Loggrs.Warn(err.Error())
					continue
				}
			}
		}
	}
	util.Loggrs.Info(client, "Task Encrypt ->: Finished")
}
