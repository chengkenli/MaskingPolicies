/*
 *@author  chengkenli
 *@project StarRocksDict
 *@package SetMaskPolicy
 *@file    SetMaskPolicyOperation
 *@date    2025/12/5 15:54
 */

package SetMaskPolicy

import (
	"MaskingPolicies/tools"
	"MaskingPolicies/util"
	"fmt"
	"gorm.io/gorm"
	"strings"
)

// 对policy关联的字段进行unset释放
// @parm db数据库连接对象
// @parm schema
// @parm column
func operationPolicyUnset(db *gorm.DB, table, column string) error {
	stmt := fmt.Sprintf("ALTER TABLE %s MODIFY COLUMN %s UNSET MASKING POLICY", table, column)
	r := db.Exec(stmt)
	if r.Error != nil {
		return r.Error
	}
	util.Loggrs.Info(logfix, fmt.Sprintf("unset [%s].[%s]", table, column))
	return nil
}

// 清理某个policy
// @parm db数据库连接对象
// @parm schema
// @parm column
func operationPolicyDrop(db *gorm.DB, database, policyname string) error {
	stmt := fmt.Sprintf("USE %s;DROP MASKING POLICY %s", database, policyname)
	r := db.Exec(stmt)
	if r.Error != nil {
		return r.Error
	}
	util.Loggrs.Info(logfix, fmt.Sprintf("drop [%s]", policyname))
	return nil
}

// 创建某个policy
// @parm db数据库连接对象
// @parm database
// @parm policyname
// @parm column
// @parm 覆盖层级
// @parm 字段数组，字段名,字段类型
// @parm 用户数组
func operationPolicyAddStmt(db *gorm.DB, database, policyname, column, coverage string, fields, userlist []string) error {
	stmt := fmt.Sprintf("USE %s;"+policyStmt, database, policyname, fmt.Sprintf("%s %s", column, getType(fields, column)), strings.ToUpper(rangeCover(coverage)), strings.Join(tools.RmSliceStr(userlist), ","), column)
	r := db.Exec(stmt)
	if r.Error != nil {
		return r.Error
	}
	util.Loggrs.Info(logfix, stmt)
	return nil
}

// 对policy的字段进行set绑定到对象
// @parm db数据库连接对象
// @parm schema
// @parm column
func operationPolicySet(db *gorm.DB, schema, column, policyname string) error {
	stmt := fmt.Sprintf("ALTER TABLE %s MODIFY COLUMN %s SET MASKING POLICY %s", schema, column, policyname)
	r := db.Exec(stmt)
	if r.Error != nil {
		return r.Error
	}
	util.Loggrs.Info(logfix, fmt.Sprintf("set [%s].[%s]", schema, column))
	return nil
}
