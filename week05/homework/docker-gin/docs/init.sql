-- AI 智能单词本 数据库初始化脚本
-- 使用 MySQL 8.0
-- 严禁在代码中使用 GORM AutoMigrate，所有表结构以此脚本为唯一来源

CREATE DATABASE IF NOT EXISTS wordbook DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE wordbook;

-- 用户表
CREATE TABLE IF NOT EXISTS `users` (
  `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '用户主键',
  `username`      VARCHAR(64) NOT NULL COMMENT '用户名，登录唯一标识',
  `password_hash` VARCHAR(255) NOT NULL COMMENT 'bcrypt 哈希后的密码，禁止明文存储',
  `created_at`    DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '注册时间',
  `updated_at`    DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '最后更新时间',
  `deleted_at`    DATETIME(3) NULL COMMENT '软删除时间，NULL 表示未删除',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_username` (`username`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

-- 用户单词本表
CREATE TABLE IF NOT EXISTS `user_words` (
  `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '单词记录主键',
  `user_id`     BIGINT UNSIGNED NOT NULL COMMENT '所属用户 ID，外键关联 users.id',
  `word`        VARCHAR(128) NOT NULL COMMENT '单词（小写+trim 规范化存储）',
  `definition`  TEXT NOT NULL COMMENT 'AI 生成的中文释义',
  `examples`    JSON NOT NULL COMMENT 'AI 生成的 3 条英文例句，JSON 数组格式',
  `ai_provider` VARCHAR(32) NOT NULL COMMENT 'AI 来源：deepseek 或 qwen',
  `created_at`  DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '保存时间',
  `updated_at`  DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '最后更新时间',
  `deleted_at`  DATETIME(3) NULL COMMENT '软删除时间，NULL 表示未删除',
  PRIMARY KEY (`id`),
  -- 同一用户不能重复保存同一单词（软删后可重新保存，需在应用层先恢复或另行插入）
  UNIQUE KEY `uniq_user_word` (`user_id`, `word`),
  -- 分页列表常用查询：当前用户 + 未软删 + 按创建时间排序
  KEY `idx_user_list` (`user_id`, `deleted_at`, `created_at`),
  CONSTRAINT `fk_user_words_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户单词本记录表';
