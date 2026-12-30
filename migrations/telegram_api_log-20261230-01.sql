-- +migrate Up
CREATE TABLE IF NOT EXISTS `telegram_api_log` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '自增ID',
  `bot_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT 'TG Bot ID',
  `api_method` varchar(64) NOT NULL DEFAULT '' COMMENT 'tgbotapi 方法',
  `request_params` text COMMENT '传给 tgbotapi 的参数',
  `response_result` text COMMENT 'tgbotapi 方法返回结果',
  `success` tinyint NOT NULL DEFAULT '0' COMMENT '方法是否成功 0.失败 1.成功',
  `error_message` text COMMENT 'tgbotapi 方法返回的错误',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_bot_id` (`bot_id`),
  KEY `idx_api_method` (`api_method`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='Telegram API调用日志表';

-- +migrate Down
DROP TABLE IF EXISTS `telegram_api_log`;
