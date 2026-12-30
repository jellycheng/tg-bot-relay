-- +migrate Up
CREATE TABLE IF NOT EXISTS `illegal_request_log` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '自增ID',
  `url` varchar(2048) NOT NULL DEFAULT '' COMMENT '请求 URL',
  `method` varchar(16) NOT NULL DEFAULT '' COMMENT '请求方法',
  `body` text COMMENT '请求 body',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '记录时间',
  PRIMARY KEY (`id`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='非法请求记录表';

-- +migrate Down
DROP TABLE IF EXISTS `illegal_request_log`;