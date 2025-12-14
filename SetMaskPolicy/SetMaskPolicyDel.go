/*
 *@author  chengkenli
 *@project StarRocksDict
 *@package SetMaskPolicy
 *@file    SetMaskPolicyDel
 *@date    2025/12/5 13:37
 */

package SetMaskPolicy

import (
	"MaskingPolicies/util"
	"fmt"
	"gorm.io/gorm"
)

// 执行删除某个policy操作
// @parm db数据库连接对象
// @parm maskPolicy{}
// @parm []string,result err
func maskPolicyDelOne(db *gorm.DB, item maskPolicy) error {

	err := operationPolicyUnset(db, fmt.Sprintf("%s.%s.%s", item.REF_CATALOG, item.REF_DATABASE, item.REF_OBJECT_NAME), item.REF_COLUMN)
	if err != nil {
		util.Loggrs.Error(logfix, err.Error())
		return err
	}
	err = operationPolicyDrop(db, item.POLICY_DATABASE, item.POLICY_NAME)
	if err != nil {
		util.Loggrs.Error(logfix, err.Error())
		return err
	}
	return nil
}
