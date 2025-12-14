/*
 *@author  chengkenli
 *@project StarRocksDict
 *@package SetMaskPolicy
 *@file    SetMaskPolicyAdd
 *@date    2025/12/5 13:38
 */

package SetMaskPolicy

import (
	"MaskingPolicies/util"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"strings"
	"time"
)

// 执行新建policy操作
// @parm db数据库连接对象
// @parm []string --table,user
// @parm client ip
func maskPolicyInstanceOne(db *gorm.DB, e PolicyJson, schema string, fields []string) error {
	userlist := maskUserFilter("add", strings.Split(e.User, ","), nil)

	tag := strings.Split(schema, ".")
	if len(tag) != 4 {
		util.Loggrs.Error(logfix, "data length is nil")
		return errors.New("data length is nil")
	}
	catalog := tag[0]
	database := tag[1]
	table := tag[2]
	column := tag[3]

	policyname := fmt.Sprintf("%s__%s__%s", rangerLabel(e), time.Now().Format("20060102"), column)
	err := operationPolicyAddStmt(db, "MASKING_POLICIES", policyname, column, e.Coverage, fields, userlist)
	if err != nil {
		util.Loggrs.Error(logfix, err.Error())
		return err
	}
	err = operationPolicySet(db, fmt.Sprintf("%s.%s.%s", catalog, database, table), column, policyname)
	if err != nil {
		util.Loggrs.Error(logfix, err.Error())
		return err
	}
	return nil
}
