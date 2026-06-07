CREATE TABLE `test_user` (
     `id` int NOT NULL AUTO_INCREMENT,
     `name` varchar(10) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
     `age` int DEFAULT NULL,
     `gender` tinyint DEFAULT NULL,
     PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=10 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;