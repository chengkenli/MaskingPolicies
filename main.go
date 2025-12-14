/*
 *@author  chengkenli
 *@project MaskingPolicies
 *@package MaskingPolicies
 *@file    main
 *@date    2025/12/12 10:47
 */

package main

import (
	"MaskingPolicies/app"
	_ "MaskingPolicies/init"
	"MaskingPolicies/util"
)

func main() {
	util.Init()
	app.App()
}
