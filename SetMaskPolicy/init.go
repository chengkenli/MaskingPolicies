/*
 *@author  chengkenli
 *@project StarRocksDict
 *@package SetMaskPolicy
 *@file    init
 *@date    2025/12/5 13:32
 */

package SetMaskPolicy

type PolicyJson struct {
	Starrocks string `json:"starrocks"` /*集群*/
	User      string `json:"user"`      /*授予用户*/
	Table     string `json:"table"`     /*表名*/
	Columns   string `json:"columns"`   /*字段名*/
	Masking   string `json:"masking"`   /*encrypt?decrypt?*/
	Coverage  string `json:"coverage"`  /*覆盖等级，global?session?*/
}

type maskPolicy struct {
	POLICY_DATABASE, POLICY_NAME, POLICY_TYPE, REF_CATALOG, REF_DATABASE, REF_OBJECT_NAME, REF_COLUMN, Stmt string
	Username                                                                                                []string
}

const policyStmt = `CREATE MASKING POLICY IF NOT EXISTS %s AS
(%s) RETURNS string ->
CASE 
    WHEN replace(split(current_user(),'@')[1],"'","") %s (%s) THEN '******masking******'
	ELSE %s
END
COMMENT "FOR <col> COLUMN MASKING"`

// 全局加密
/*{
	"starrocks":"<集群名称>",
	"user":"",
	"submit":"<发起人>",
	"table":"<表名>",
	"columns":"<字段名>",
	"masking":"encrypt",
	"policyname":"<工单号>",
	"coverage":"global"
}*/
