package database

import (
	"Web3_HomeWork/GoLang/Task4/Blog/config"
	//postModel "Web3_HomeWork/GoLang/Task4/Blog/internal/post/model"
	//userModel "Web3_HomeWork/GoLang/Task4/Blog/internal/user/model"
	commentModel "Web3_HomeWork/GoLang/Task4/Blog/internal/comment/model"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/logger"
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
	"time"
)

var DB *gorm.DB

func InitDatabase() {
	conString := config.AppConfig.DatabaseSettings.DatabaseURI
	var err error
	DB, err = gorm.Open(mysql.Open(conString), &gorm.Config{
		//启用 SQL 预编译（Prepared Statement）缓存-> 重复执行的 SQL 语句会被预编译并缓存，减少数据库编译 SQL 的开销，提升性能
		PrepareStmt: true,
		//用于自定义表名和字段名的映射规则
		NamingStrategy: schema.NamingStrategy{
			//禁用表名复数形式
			SingularTable: true,
			//禁用表名和字段名的自动小写转换
			NoLowerCase: true,
		},
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})
	if err != nil {
		panic(fmt.Sprintf("不能连接到数据库 : %s", err.Error()))
	}
	initMigrator()
}

func initMigrator() {
	var dbTable = []interface{}{
		//&userModel.User{},
		//&postModel.Post{},
		&commentModel.Comment{},
	}
	for _, table := range dbTable {
		err := DB.Migrator().DropTable(table)
		if err != nil {
			logger.Error("DropTable table -> ", err.Error())
			panic(err)
			return
		}
	}
	err := DB.AutoMigrate(dbTable...)
	if err != nil {
		logger.Error("AutoMigrate table -> ", err.Error())
		panic("自动创建表结构失败: " + err.Error())
		return
	}

	println("表结构已重置（删除并重新创建）")
}
