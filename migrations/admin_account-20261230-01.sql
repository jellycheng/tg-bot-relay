-- +migrate Up
CREATE TABLE IF NOT EXISTS `admin_account` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '账号ID',
  `username` varchar(64) NOT NULL COMMENT '用户名',
  `password` varchar(255) NOT NULL COMMENT '密码哈希',
  `name` varchar(64) NOT NULL DEFAULT '' COMMENT '姓名',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态 0.禁用 1.正常',
  `is_super_admin` tinyint NOT NULL DEFAULT '0' COMMENT '是否超级管理员 0.否 1.是',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_username` (`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='管理端账号表';

-- +migrate Down
DROP TABLE IF EXISTS `admin_account`;
