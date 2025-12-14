/*
 *@author  chengkenli
 *@project MaskingPolicies
 *@package SetMaskPolicy
 *@file    GetMaskPoliciesID
 *@date    2025/12/12 11:23
 */

package SetMaskPolicy

import (
	"MaskingPolicies/util"
	"encoding/json"
	"fmt"
	"gorm.io/gorm"
)

func MaskPoliciesID(db *gorm.DB) {
	var m []map[string]interface{}
	r := db.Raw("select * from default_catalog.sys.policy_references").Scan(&m)
	if r.Error != nil {
		fmt.Println(r.Error.Error())
		return
	}

	for _, m2 := range m {
		if m2["POLICY_NAME"].(string) != util.P.Id {
			continue
		}
		var mask []map[string]interface{}
		r := db.Raw(fmt.Sprintf("USE %s;SHOW CREATE MASKING POLICY %s", m2["POLICY_DATABASE"], m2["POLICY_NAME"])).Scan(&mask)
		if r.Error != nil {
			fmt.Println(r.Error.Error())
			continue
		}
		indent, _ := json.MarshalIndent(mask, "", "  ")
		util.Loggrs.Info(string(indent))
	}
}
