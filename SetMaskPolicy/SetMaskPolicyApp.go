/*
 *@author  chengkenli
 *@project StarRocksDict
 *@package SetMaskPolicy
 *@file    SetMaskPolicyApp
 *@date    2025/12/5 13:34
 */

package SetMaskPolicy

import (
	"MaskingPolicies/conn"
	"MaskingPolicies/util"
)

// SetMaskPoliciesApp
// 加解密函数主体
// @parm
// @result
func SetMaskPoliciesApp(e PolicyJson, client string) {
	db, err := conn.StarRocks(e.Starrocks)
	if err != nil {
		util.Loggrs.Error(err.Error())
		return
	}
	// list
	if util.P.List {
		MaskPoliciesList(db)
		return
	}
	// id
	if util.P.Id != "" {
		MaskPoliciesID(db)
		return
	}

	fields := explanField(db, e)
	// 这是全局加解密环节
	if e.User == "" && e.Coverage == "global" {
		maskPolicyGlobal(db, e, fields, client)
		return
	}

	switch e.Masking {
	case "encrypt":
		maskPolicyEncrypt(db, e, fields, client)
	case "decrypt":
		maskPolicyDecrypt(db, e, fields, client)
	default:
	}
}
