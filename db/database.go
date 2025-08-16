package db

import (
    "context"
    "im_server/models"
    "os"
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
    "github.com/go-redis/redis/v8"
)

var (
    DB *gorm.DB
    Redis *redis.Client
    Ctx = context.Background()
)

func Connect() {
    // 连接 MySQL
    // 从环境变量中读取 DSN
    dsn := os.Getenv("DSN")
    if dsn==""{
        dsn = "your_app_user:StrongPassword!234@tcp(127.0.0.1:3306)/im_db?charset=utf8mb4&parseTime=True&loc=Local"
    }
    
    db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
    if err != nil {
        panic("failed to connect database: " + err.Error())
    }
    db.AutoMigrate(&models.User{})
    DB = db

    // 从环境变量中读取 Redis 地址
    redisAddr := os.Getenv("REDIS_ADDR")
    if redisAddr == "" {
        redisAddr = "localhost:6379"
    }

    // 连接 Redis
    rdb := redis.NewClient(&redis.Options{
        Addr:     redisAddr, // Redis 地址
        Password: "",               // 默认无密码
        DB:       0,                // 默认数据库
    })

    // 检查 Redis 连接
    _, err = rdb.Ping(Ctx).Result()
    if err != nil {
        panic("failed to connect redis: " + err.Error())
    }
    Redis = rdb
}
