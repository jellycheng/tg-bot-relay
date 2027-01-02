-- +migrate Up
CREATE TABLE IF NOT EXISTS `app` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '自增ID',
  `app_name` varchar(128) NOT NULL DEFAULT '' COMMENT '应用名称，可选',
  `app_id` varchar(64) NOT NULL DEFAULT '' COMMENT '接入方唯一标识，对应请求头 X-App-Id',
  `app_secret` varchar(512) NOT NULL DEFAULT '' COMMENT '接入密钥，用于签名校验',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态 0停用 1启用',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_app_id` (`app_id`),
  KEY `idx_status` (`status`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='外部接入应用表';

-- +migrate Down
DROP TABLE IF EXISTS `app`;