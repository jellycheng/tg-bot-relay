-- +migrate Up
CREATE TABLE IF NOT EXISTS `message` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '自增ID',
  `bot_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '关联 tg_bot.id',
  `url` varchar(2048) NOT NULL DEFAULT '' COMMENT '请求 URL',
  `method` varchar(16) NOT NULL DEFAULT '' COMMENT '请求方法',
  `body` text COMMENT '请求 body',
  `relay_url` varchar(512) NOT NULL DEFAULT '' COMMENT '中转地址',
  `relay_status` tinyint NOT NULL DEFAULT '0' COMMENT '中转状态 0待中转 1中转成功 2中转失败',
  `relay_fail_count` int NOT NULL DEFAULT '0' COMMENT '中转失败次数',
  `relay_count` int NOT NULL DEFAULT '0' COMMENT '累计中转次数',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '记录时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_bot_id` (`bot_id`),
  KEY `idx_relay_status` (`relay_status`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='TG回调合法消息表';

-- +migrate Down
DROP TABLE IF EXISTS `message`;