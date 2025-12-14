/*
 *@author  chengkenli
 *@project StarRocksDict
 *@package SetMaskPolicy
 *@file    SetMaskPolicyExec
 *@date    2025/12/5 13:39
 */

package SetMaskPolicy

import (
	"MaskingPolicies/tools"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"strings"
)

const logfix = "Task Exec ->: "

// 执行重置policy操作
// @parm db数据库连接对象
// @parm maskPolicy
func maskPolicyExec(db *gorm.DB, item maskPolicy, action string, e PolicyJson, fields []string) error {
	err := operationPolicyUnset(db, fmt.Sprintf("%s.%s.%s", item.REF_CATALOG, item.REF_DATABASE, item.REF_OBJECT_NAME), item.REF_COLUMN)
	if err != nil {
		return err
	}

	err = operationPolicyDrop(db, item.POLICY_DATABASE, item.POLICY_NAME)
	if err != nil {
		return err
	}

	userlist := maskUserFilter(action, strings.Split(e.User, ","), tools.RmEmpStrInPlace(&item.Username))
	if userlist == nil {
		return errors.New("userlist is nil")
	}

	for _, column := range strings.Split(e.Columns, ",") {

		err := operationPolicyAddStmt(db, item.POLICY_DATABASE, item.POLICY_NAME, column, getNotin(item, e).Coverage, fields, userlist)
		if err != nil {
			continue
		}
		for _, table := range strings.Split(e.Table, ",") {
			err := operationPolicySet(db, table, column, item.POLICY_NAME)
			if err != nil {
				continue
			}
		}
	}
	return nil
}
