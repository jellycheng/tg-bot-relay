-- +migrate Up
CREATE TABLE IF NOT EXISTS `tg_bot` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '自增ID',
  `secret_token` varchar(256) NOT NULL COMMENT 'Secret Token，用于 X-Telegram-Bot-Api-Secret-Token 验证',
  `name` varchar(128) NOT NULL DEFAULT '' COMMENT 'Bot显示名称',
  `bot_token` varchar(512) NOT NULL COMMENT 'Bot Token，加密存储',
  `relay_url` varchar(512) NOT NULL DEFAULT '' COMMENT '中转地址，收到TG内容后转发到该地址',
  `remark` varchar(255) NOT NULL DEFAULT '' COMMENT '备注',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态 0.禁用 1.正常',
  `webhook_status` tinyint NOT NULL DEFAULT '0' COMMENT 'Webhook状态 0待设置 1设置成功 2设置失败 3取消设置',
  `app_id` varchar(64) DEFAULT NULL COMMENT '关联接入应用 app.app_id（X-App-Id），可选',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_secret_token` (`secret_token`),
  KEY `idx_app_id` (`app_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='TG Bot配置表';

-- +migrate Down
DROP TABLE IF EXISTS `tg_bot`;
