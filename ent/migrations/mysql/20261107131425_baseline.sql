-- Create "disqus_settings" table
CREATE TABLE `disqus_settings` (`id` int unsigned NOT NULL AUTO_INCREMENT, `shortname` varchar(64) NOT NULL DEFAULT '', `node_types` json NULL, `load_on` varchar(16) NOT NULL DEFAULT 'scroll', `thread_by` varchar(16) NOT NULL DEFAULT 'node', PRIMARY KEY (`id`)) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
