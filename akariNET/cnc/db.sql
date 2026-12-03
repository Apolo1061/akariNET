CREATE DATABASE IF NOT EXISTS akaridb;
USE akaridb;

CREATE TABLE `plans` (
  `id` int unsigned AUTO_INCREMENT,
  `name` varchar(32) NOT NULL UNIQUE,
  `max_time` int unsigned NOT NULL,
  `cooldown` int unsigned NOT NULL,
  `max_bots` int DEFAULT '-1',
  `is_admin` tinyint(1) DEFAULT '0',
  `api_acces` tinyint(1) DEFAULT '0',
  PRIMARY KEY (`id`)
);

INSERT INTO plans (name, max_time, cooldown, max_bots, is_admin, api_acces) VALUES 
('admin', 3600, 0, -1, 1, 1), -- 3600s de ataque, sin cooldown, ilimitado, admin, con acceso a api
('vanguard', 1200, 0, -1, 0, 1),
('ultra', 600, 30, -1, 0, 1),
('standart', 300, 60, -1, 0, 0),
('free', 60, 120, 30, 0, 0); 

CREATE TABLE `users` (
  `id` int unsigned AUTO_INCREMENT,
  `username` varchar(32) NOT NULL UNIQUE,
  `password` varchar(32) NOT NULL,
  `plan_id` int unsigned NOT NULL,
  `expiry` int unsigned NOT NULL,
  `api_key` text,
  PRIMARY KEY (`id`),
  FOREIGN KEY (`plan_id`) REFERENCES `plans`(`id`)
);

INSERT INTO users (username, password, plan_id, expiry) 
VALUES ('akari2027', 'nose2027xd', (SELECT id FROM plans WHERE name='admin'), UNIX_TIMESTAMP() + 315360000);

CREATE TABLE `history` (
  `id` int unsigned AUTO_INCREMENT,
  `user_id` int unsigned NOT NULL,
  `time_sent` int unsigned NOT NULL,
  `duration` int unsigned NOT NULL,
  `command` text NOT NULL,
  `max_bots` int DEFAULT '-1',
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`)
);

CREATE TABLE `blacklist` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `prefix` varchar(16) DEFAULT NULL,
  `netmask` tinyint unsigned DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `prefix` (`prefix`)
);