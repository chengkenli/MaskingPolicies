/*
 *@author  chengkenli
 *@project MaskingPolicies
 *@package app
 *@file    app
 *@date    2025/12/12 10:47
 */

package app

import (
	"MaskingPolicies/SetMaskPolicy"
	"MaskingPolicies/util"
)

func App() {
	e := SetMaskPolicy.PolicyJson{
		Starrocks: util.P.App,
		User:      util.P.User,
		Table:     util.P.Table,
		Columns:   util.P.Columns,
		Masking:   util.P.Masking,
		Coverage:  util.P.Coverage,
	}
	if util.P.Table == "" && util.P.Columns == "" && util.P.Id == "" {
		util.P.List = true
	}
	SetMaskPolicy.SetMaskPoliciesApp(e, "masking pilicies ")
}
