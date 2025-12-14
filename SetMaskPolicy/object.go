/*
 *@author  chengkenli
 *@project StarRocksDict
 *@package SetMaskPolicy
 *@file    object
 *@date    2025/12/5 13:41
 */

package SetMaskPolicy

import (
	"MaskingPolicies/tools"
	"MaskingPolicies/util"
	"fmt"
	"gorm.io/gorm"
	"strings"
	"time"
)

// 从常用函数中读出覆盖等级
// @parm key e.coverage
// @parm val in?not in?
func rangeCover(key string) string {
	var coverage string
	switch key {
	case "global":
		coverage = "not in"
	case "session":
		coverage = "in"
	default:
		coverage = "in"
	}
	return coverage
}

// 根据用户传进来的覆盖等级和加解密方式，生成对应的policy名称前缀
// @parm PolicyJson{}
// @result label
func rangerLabel(e PolicyJson) string {
	var label string
	switch e.Coverage {
	case "global":
		switch e.Masking {
		case "encrypt":
			label = "globalsEncrypt__keyDecrypt"
		case "decrypt":
			label = "globalsDecrypt__keyEncrypt"
		}
	case "session":
		switch e.Masking {
		case "encrypt":
			label = "sessionDecrypt__keyEncrypt"
		case "decrypt":
			label = "sessionEncrypt__keyDecrypt"
		}
	default:
		switch e.Masking {
		case "encrypt":
			label = "sessionDecrypt__keyEncrypt"
		case "decrypt":
			label = "sessionEncrypt__keyDecrypt"
		}
	}
	return label
}

// 根据用户输入的覆盖等级，判断policy是否已经存在
// @parm PolicyJson{}
// @parm maskPolicy{}
// @parm bool
func envInstance(e PolicyJson, item maskPolicy) bool {
	return strings.Contains(item.Stmt, strings.ToUpper(rangeCover(e.Coverage)))
}

// 根据表名，字段，解析得到这个字段的类型
func explanField(db *gorm.DB, e PolicyJson) []string {
	var data []string
	for _, tablename := range strings.Split(e.Table, ",") {
		var m []map[string]interface{}
		r := db.Raw("desc " + tablename).Scan(&m)
		if r.Error != nil {
			util.Loggrs.Error(r.Error.Error())
			continue
		}
		for _, m2 := range m {
			Field := m2["Field"].(string)
			Type := m2["Type"].(string)

			columns := strings.Split(e.Columns, ",")
			if !tools.StrInSlice(Field, columns) {
				continue
			}

			for _, column := range columns {
				if Field == column {
					data = append(data, fmt.Sprintf("%s %s", Field, Type))
				}
			}
		}
	}
	return tools.RmSliceStr(data)
}

// 执行新建policy操作
// @parm db数据库连接对象
// @parm []string --table,user
// @parm client ip
func maskPolicyInstance(db *gorm.DB, e PolicyJson, fields []string) ([]string, error) {
	var result []string
	userlist := maskUserFilter("add", strings.Split(e.User, ","), nil)

	for _, column := range strings.Split(e.Columns, ",") {
		policyname := fmt.Sprintf("%s__%s__%s", rangerLabel(e), time.Now().Format("20060102"), column)

		stmt := fmt.Sprintf("USE MASKING_POLICIES;"+policyStmt, policyname, fmt.Sprintf("%s %s", column, getType(fields, column)), strings.ToUpper(rangeCover(e.Coverage)), strings.Join(tools.RmSliceStr(userlist), ","), column)
		result = append(result, stmt)
		r := db.Exec(stmt)
		if r.Error != nil {
			return result, r.Error
		}

		for _, table := range strings.Split(e.Table, ",") {
			apply := fmt.Sprintf("ALTER TABLE %s MODIFY COLUMN %s SET MASKING POLICY %s", table, column, policyname)
			result = append(result, apply)
			r := db.Exec(apply)
			if r.Error != nil {
				return result, r.Error
			}
		}
	}

	return result, nil
}

// 根据字段名从字段数据中获取字段类型
// @parm []string{item_nbr varchar,upc varchar}
// @parm string item_nbr
// @result varchar?
func getType(fields []string, key string) string {
	for _, field := range fields {
		tag := strings.Split(field, " ")
		if key == tag[0] {
			return tag[1]
		}
	}
	return ""
}

// 对用户数组进行筛选，增、删
// @parm action 行为,add,remove
// @parm user 操作用户
// @parm userlist 用户原数组
// @result 处理后的返回数组
func maskUserFilter(action string, user, userlist []string) []string {
	var userarray, users []string
	switch action {
	case "add":
		userlist = append(userlist, user...)
		userarray = append(userarray, userlist...)
	case "remove":
		for _, item := range user {
			userarray = append(userarray, tools.RmInSlice(userlist, item)...)
		}
	}
	for _, item := range userarray {
		users = append(users, fmt.Sprintf("'%s'", item))
	}
	return users
}

// 根据catalog.database.tablename.column 从 policy body数组中提出policy body单例
// @parm []maskPolicy
// @parm catalog.database.tablename.column
// @result maskPolicy
func getpolicyitem(data []maskPolicy, oldColKey string) maskPolicy {
	for _, item := range data {
		if oldColKey == fmt.Sprintf("%s.%s.%s.%s", item.REF_CATALOG, item.REF_DATABASE, item.REF_OBJECT_NAME, item.REF_COLUMN) {
			return item
		}
	}
	return maskPolicy{}
}

// 根据policy信息判断stmt中是否带有not in
// @parm maskPolicy{}
// @result bool
func getNotin(item maskPolicy, e PolicyJson) PolicyJson {
	if strings.Contains(item.Stmt, "NOT IN") {
		return PolicyJson{
			Starrocks: e.Starrocks,
			User:      e.User,
			Table:     e.Table,
			Columns:   e.Columns,
			Masking:   e.Masking,
			Coverage:  "global",
		}
	}
	return e
}
