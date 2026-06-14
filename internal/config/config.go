package config

import (
    "github.com/spf13/viper"
)

type Config struct {
    App     AppConfig
    DB      DBConfig
    JWT     JWTConfig
    Storage StorageConfig
    Minio   MinioConfig
}

type AppConfig struct {
    Port string
    Env  string
}

type DBConfig struct {
    DSN string
}

type JWTConfig struct {
    Secret     string
    ExpireHour int
}

type StorageConfig struct {
    ChunkSizeBytes int64
    ReplicaCount   int
    BasePath       string
}

type MinioConfig struct {
    Endpoint  string
    AccessKey string
    SecretKey string
    Bucket    string
    UseSSL    bool
}

func Load() (*Config, error) {
    viper.SetConfigFile("../../.env")
    viper.AutomaticEnv()

    viper.SetDefault("PORT", "8080")
    viper.SetDefault("APP_ENV", "development")
    viper.SetDefault("CHUNK_SIZE_BYTES", 5242880)
    viper.SetDefault("REPLICA_COUNT", 2)
    viper.SetDefault("STORAGE_BASE_PATH", "./data")
    viper.SetDefault("MINIO_BUCKET", "file-storage")
    viper.SetDefault("MINIO_USE_SSL", false)

    if err := viper.ReadInConfig(); err != nil {
        return nil, err
    }

    cfg := &Config{
        App: AppConfig{
            Port: viper.GetString("PORT"),
            Env:  viper.GetString("APP_ENV"),
        },
        DB: DBConfig{
            DSN: viper.GetString("DB_DSN"),
        },
        JWT: JWTConfig{
            Secret:     viper.GetString("JWT_SECRET"),
            ExpireHour: viper.GetInt("JWT_EXPIRE_HOUR"),
        },
        Storage: StorageConfig{
            ChunkSizeBytes: viper.GetInt64("CHUNK_SIZE_BYTES"),
            ReplicaCount:   viper.GetInt("REPLICA_COUNT"),
            BasePath:       viper.GetString("STORAGE_BASE_PATH"),
        },
        Minio: MinioConfig{
            Endpoint:  viper.GetString("MINIO_ENDPOINT"),
            AccessKey: viper.GetString("MINIO_ACCESS_KEY"),
            SecretKey: viper.GetString("MINIO_SECRET_KEY"),
            Bucket:    viper.GetString("MINIO_BUCKET"),
            UseSSL:    viper.GetBool("MINIO_USE_SSL"),
        },
    }
    return cfg, nil
}
