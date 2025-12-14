/*
 *@author  chengkenli
 *@project StarRocksQueris
 *@package util
 *@file    def
 *@date    2024/8/7 14:44
 */

package util

import (
	"github.com/sirupsen/logrus"
)

var (
	Loggrs   *logrus.Logger
	P        ArvgParms
	MetaLink []map[string]interface{}
	Read     ReadInConf
)

type CustomLogger struct{}

func (l *CustomLogger) Errorf(format string, v ...interface{}) {}
func (l *CustomLogger) Warnf(format string, v ...interface{})  {} // 忽略 WARN
func (l *CustomLogger) Debugf(format string, v ...interface{}) {}

type ArvgParms struct {
	App      string
	Help     bool
	List     bool
	User     string
	Table    string
	Columns  string
	Masking  string
	Coverage string
	Id       string
}

type ConnectParms struct {
	Host       string
	Port       int
	User       string
	Pass       string
	Base       string
	Uri        string
	AaccessKey string
	SecretKey  string
}

type ReadInConf struct {
	Metadb struct {
		Host     string `json:"host"`
		Port     int    `json:"port"`
		User     string `json:"user"`
		Password string `json:"password"`
		Base     string `json:"base"`
	} `json:"metadb"`
	Log struct {
		Path string `json:"path"`
	} `json:"log"`
}
