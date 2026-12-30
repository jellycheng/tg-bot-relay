-- +migrate Up
CREATE TABLE IF NOT EXISTS `admin_login_token` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `admin_id` bigint unsigned NOT NULL COMMENT '账号ID',
  `token` varchar(128) NOT NULL COMMENT '登录token，加密存储',
  `expires_at` timestamp NULL DEFAULT NULL COMMENT '过期时间，NULL 表示不过期',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态 0.失效 1.有效',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_token` (`token`),
  KEY `idx_admin_id` (`admin_id`),
  KEY `idx_expires_at` (`expires_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='管理端登录token表';

-- +migrate Down
DROP TABLE IF EXISTS `admin_login_token`;
