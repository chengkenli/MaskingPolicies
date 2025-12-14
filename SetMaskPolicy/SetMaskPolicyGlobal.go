/*
 *@author  chengkenli
 *@project StarRocksDict
 *@package SetMaskPolicy
 *@file    SetMaskPolicyGlobal
 *@date    2025/12/5 13:53
 */

package SetMaskPolicy

import (
	"MaskingPolicies/tools"
	"MaskingPolicies/util"
	"fmt"
	"gorm.io/gorm"
	"strings"
)

// maskPolicyGlobal
// 全局加解密
// @parm db数据库连接对象
// @parm PolicyJson{}
// @parm fields
// @parm client ip
func maskPolicyGlobal(db *gorm.DB, e PolicyJson, fields []string, client string) {

	data := maskPolicyData(db)

	// 获取整个已存在的policy数据，并晒出对应的catalog.database.tablename.column
	var oldColKey []string
	for _, item := range data {
		oldColKey = append(oldColKey, fmt.Sprintf("%s.%s.%s.%s", item.REF_CATALOG, item.REF_DATABASE, item.REF_OBJECT_NAME, item.REF_COLUMN))
	}

	// 主体
	for _, tablename := range strings.Split(e.Table, ",") {
		for _, column := range strings.Split(e.Columns, ",") {
			col := fmt.Sprintf("%s.%s", tablename, column)
			item := getpolicyitem(data, col)
			if tools.StrInSlice(col, oldColKey) {
				// 如果现有的配置和设想的配置不一样，是不是要发起重置?
				if !envInstance(e, item) {
					util.Loggrs.Info(client, "Task Global Encrypt ->: ", fmt.Sprintf("[%s] reset policy", column))
					// body...
					// 先删除当前的policy
					err := maskPolicyDelOne(db, item)
					if err != nil {
						continue
					}
					// 再创建一个新的policy
					maskPolicyInstanceOne(db, e, col, fields)
				}
			} else {
				maskPolicyInstanceOne(db, e, col, fields)
			}
		}
	}
	util.Loggrs.Info(client, "Task Global Encrypt ->: Finished")
}
