
/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;
DROP TABLE IF EXISTS `sourcebuild-geo-account-disable`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-account-disable` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `user_id` bigint unsigned DEFAULT NULL,
  `describe` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `release_time` datetime NOT NULL COMMENT '解封时间',
  `grade` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `status` tinyint DEFAULT NULL COMMENT '状态 1:进行中 2:已结束',
  PRIMARY KEY (`id`),
  KEY `idx_account_disable_deleted_at` (`deleted_at`),
  KEY `fk_account_disable_user` (`user_id`),
  CONSTRAINT `fk_account_disable_user` FOREIGN KEY (`user_id`) REFERENCES `sourcebuild-geo-user` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-account-disable` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-account-disable` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-account-disable` VALUES (3,'2026-05-22 14:48:27.179','2026-05-22 14:48:58.681',NULL,16,'不告诉你','2026-05-22 14:50:00','TEMP',2);
INSERT INTO `sourcebuild-geo-account-disable` VALUES (4,'2026-05-22 14:49:18.823','2026-05-22 14:50:25.844',NULL,16,'','2026-05-22 14:50:00','TEMP',2);
/*!40000 ALTER TABLE `sourcebuild-geo-account-disable` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-admin-wx-auth`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-admin-wx-auth` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `user_id` bigint unsigned DEFAULT NULL,
  `tenant_id` varchar(6) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `openid` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `role` varchar(16) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态',
  PRIMARY KEY (`id`),
  KEY `idx_admin_wx_auth_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-admin-wx-auth` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-admin-wx-auth` DISABLE KEYS */;
/*!40000 ALTER TABLE `sourcebuild-geo-admin-wx-auth` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-city`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-city` (
  `name` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '城市名称',
  `abbreviation` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '城市简称',
  `full_name` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '城市全称',
  `pinyin` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '城市拼音',
  `code` bigint DEFAULT NULL COMMENT '行政代码',
  `vote_count` bigint DEFAULT NULL COMMENT '投票数量',
  `status` tinyint NOT NULL COMMENT '状态 1:已开通 2:未开通',
  `default` tinyint DEFAULT NULL COMMENT '是否为默认城市 1:默认城市',
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_city_deleted_at` (`deleted_at`)
) ENGINE=InnoDB AUTO_INCREMENT=370 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-city` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-city` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-city` VALUES ('北京市','北京','北京市,北京市','beijing',110100,0,1,0,1,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('天津市','天津','天津市,天津市','tianjin',120100,0,1,0,2,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('石家庄市','石家庄','河北省,石家庄市','shijiazhuang',130100,0,1,0,3,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('唐山市','唐山','河北省,唐山市','tangshan',130200,0,1,0,4,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('秦皇岛市','秦皇岛','河北省,秦皇岛市','qinhuangdao',130300,0,1,0,5,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('邯郸市','邯郸','河北省,邯郸市','handan',130400,0,1,0,6,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('邢台市','邢台','河北省,邢台市','xingtai',130500,0,1,0,7,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('保定市','保定','河北省,保定市','baoding',130600,0,1,0,8,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('张家口市','张家口','河北省,张家口市','zhangjiakou',130700,0,1,0,9,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('承德市','承德','河北省,承德市','chengde',130800,0,1,0,10,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('沧州市','沧州','河北省,沧州市','cangzhou',130900,0,1,0,11,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('廊坊市','廊坊','河北省,廊坊市','langfang',131000,0,1,0,12,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('衡水市','衡水','河北省,衡水市','hengshui',131100,0,1,0,13,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('太原市','太原','山西省,太原市','taiyuan',140100,0,1,0,14,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('大同市','大同','山西省,大同市','datong',140200,0,1,0,15,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('阳泉市','阳泉','山西省,阳泉市','yangquan',140300,0,1,0,16,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('长治市','长治','山西省,长治市','changzhi',140400,0,1,0,17,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('晋城市','晋城','山西省,晋城市','jincheng',140500,0,1,0,18,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('朔州市','朔州','山西省,朔州市','shuozhou',140600,0,1,0,19,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('晋中市','晋中','山西省,晋中市','jinzhong',140700,0,1,0,20,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('运城市','运城','山西省,运城市','yuncheng',140800,0,1,0,21,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('忻州市','忻州','山西省,忻州市','xinzhou',140900,0,1,0,22,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('临汾市','临汾','山西省,临汾市','linfen',141000,0,1,0,23,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('吕梁市','吕梁','山西省,吕梁市','lüliang',141100,0,1,0,24,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('呼和浩特市','呼和浩特','内蒙古自治区,呼和浩特市','huhehaote',150100,0,1,0,25,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('包头市','包头','内蒙古自治区,包头市','baotou',150200,0,1,0,26,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('乌海市','乌海','内蒙古自治区,乌海市','wuhai',150300,0,1,0,27,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('镇江市','镇江','江苏省,镇江市','zhenjiang',321100,0,1,0,28,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('赤峰市','赤峰','内蒙古自治区,赤峰市','chifeng',150400,0,1,0,29,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('通辽市','通辽','内蒙古自治区,通辽市','tongliao',150500,0,1,0,30,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('鄂尔多斯市','鄂尔多斯','内蒙古自治区,鄂尔多斯市','eerduosi',150600,0,1,0,31,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('泰州市','泰州','江苏省,泰州市','taizhou',321200,0,1,0,32,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('呼伦贝尔市','呼伦贝尔','内蒙古自治区,呼伦贝尔市','hulunbeier',150700,0,1,0,33,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('宿迁市','宿迁','江苏省,宿迁市','suqian',321300,0,1,0,34,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('巴彦淖尔市','巴彦淖尔','内蒙古自治区,巴彦淖尔市','bayannaoer',150800,0,1,0,35,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('杭州市','杭州','浙江省,杭州市','hangzhou',330100,0,1,0,36,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('乌兰察布市','乌兰察布','内蒙古自治区,乌兰察布市','wulanchabu',150900,0,1,0,37,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('宁波市','宁波','浙江省,宁波市','ningbo',330200,0,1,0,38,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('兴安盟','兴安','内蒙古自治区,兴安盟','xingan',152200,0,1,0,39,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('温州市','温州','浙江省,温州市','wenzhou',330300,0,1,0,40,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('嘉兴市','嘉兴','浙江省,嘉兴市','jiaxing',330400,0,1,0,41,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('锡林郭勒盟','锡林郭勒','内蒙古自治区,锡林郭勒盟','xilinguole',152500,0,1,0,42,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('湖州市','湖州','浙江省,湖州市','huzhou',330500,0,1,0,43,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('阿拉善盟','阿拉善','内蒙古自治区,阿拉善盟','alashan',152900,0,1,0,44,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('沈阳市','沈阳','辽宁省,沈阳市','shenyang',210100,0,1,0,45,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('绍兴市','绍兴','浙江省,绍兴市','shaoxing',330600,0,1,0,46,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('大连市','大连','辽宁省,大连市','dalian',210200,0,1,0,47,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('鞍山市','鞍山','辽宁省,鞍山市','anshan',210300,1,1,0,48,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('抚顺市','抚顺','辽宁省,抚顺市','fushun',210400,0,1,0,49,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('本溪市','本溪','辽宁省,本溪市','benxi',210500,0,1,0,50,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('金华市','金华','浙江省,金华市','jinhua',330700,0,1,0,51,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('丹东市','丹东','辽宁省,丹东市','dandong',210600,0,1,0,52,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('衢州市','衢州','浙江省,衢州市','quzhou',330800,0,1,0,53,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('锦州市','锦州','辽宁省,锦州市','jinzhou',210700,0,1,0,54,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('舟山市','舟山','浙江省,舟山市','zhoushan',330900,0,1,0,55,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('营口市','营口','辽宁省,营口市','yingkou',210800,0,1,0,56,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('台州市','台州','浙江省,台州市','taizhou',331000,0,1,0,57,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('阜新市','阜新','辽宁省,阜新市','fuxin',210900,0,1,0,58,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('丽水市','丽水','浙江省,丽水市','lishui',331100,0,1,0,59,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('辽阳市','辽阳','辽宁省,辽阳市','liaoyang',211000,0,1,0,60,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('合肥市','合肥','安徽省,合肥市','hefei',340100,0,1,0,61,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('盘锦市','盘锦','辽宁省,盘锦市','panjin',211100,0,1,0,62,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('芜湖市','芜湖','安徽省,芜湖市','wuhu',340200,0,1,0,63,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('铁岭市','铁岭','辽宁省,铁岭市','tieling',211200,0,1,0,64,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('朝阳市','朝阳','辽宁省,朝阳市','chaoyang',211300,0,1,0,65,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('蚌埠市','蚌埠','安徽省,蚌埠市','bengbu',340300,0,1,0,66,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('葫芦岛市','葫芦岛','辽宁省,葫芦岛市','huludao',211400,0,1,0,67,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('长春市','长春','吉林省,长春市','changchun',220100,0,1,0,68,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('淮南市','淮南','安徽省,淮南市','huainan',340400,0,1,0,69,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('吉林市','吉林','吉林省,吉林市','jilin',220200,0,1,0,70,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('马鞍山市','马鞍山','安徽省,马鞍山市','maanshan',340500,0,1,0,71,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('淮北市','淮北','安徽省,淮北市','huaibei',340600,0,1,0,72,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('四平市','四平','吉林省,四平市','siping',220300,0,1,0,73,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('铜陵市','铜陵','安徽省,铜陵市','tongling',340700,0,1,0,74,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('辽源市','辽源','吉林省,辽源市','liaoyuan',220400,0,1,0,75,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('安庆市','安庆','安徽省,安庆市','anqing',340800,0,1,0,76,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('通化市','通化','吉林省,通化市','tonghua',220500,0,1,0,77,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('白山市','白山','吉林省,白山市','baishan',220600,0,1,0,78,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('黄山市','黄山','安徽省,黄山市','huangshan',341000,0,1,0,79,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('松原市','松原','吉林省,松原市','songyuan',220700,0,1,0,80,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('滁州市','滁州','安徽省,滁州市','chuzhou',341100,0,1,0,81,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('白城市','白城','吉林省,白城市','baicheng',220800,0,1,0,82,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('阜阳市','阜阳','安徽省,阜阳市','fuyang',341200,0,1,0,83,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('延边朝鲜族自治州','延边朝鲜族','吉林省,延边朝鲜族自治州','yanbianchaoxianzu',222400,0,1,0,84,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('哈尔滨市','哈尔滨','黑龙江省,哈尔滨市','haerbin',230100,0,1,0,85,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('宿州市','宿州','安徽省,宿州市','suzhou',341300,0,1,0,86,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('齐齐哈尔市','齐齐哈尔','黑龙江省,齐齐哈尔市','qiqihaer',230200,0,1,0,87,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('六安市','六安','安徽省,六安市','luan',341500,0,1,0,88,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('鸡西市','鸡西','黑龙江省,鸡西市','jixi',230300,0,1,0,89,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('亳州市','亳州','安徽省,亳州市','bozhou',341600,0,1,0,90,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('鹤岗市','鹤岗','黑龙江省,鹤岗市','hegang',230400,0,1,0,91,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('池州市','池州','安徽省,池州市','chizhou',341700,0,1,0,92,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('双鸭山市','双鸭山','黑龙江省,双鸭山市','shuangyashan',230500,0,1,0,93,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('大庆市','大庆','黑龙江省,大庆市','daqing',230600,0,1,0,94,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('宣城市','宣城','安徽省,宣城市','xuancheng',341800,0,1,0,95,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('伊春市','伊春','黑龙江省,伊春市','yichun',230700,0,1,0,96,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('福州市','福州','福建省,福州市','fuzhou',350100,0,1,0,97,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('佳木斯市','佳木斯','黑龙江省,佳木斯市','jiamusi',230800,0,1,0,98,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('七台河市','七台河','黑龙江省,七台河市','qitaihe',230900,0,1,0,99,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('厦门市','厦门','福建省,厦门市','xiamen',350200,0,1,0,100,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('牡丹江市','牡丹江','黑龙江省,牡丹江市','mudanjiang',231000,0,1,0,101,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('莆田市','莆田','福建省,莆田市','putian',350300,0,1,0,102,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('黑河市','黑河','黑龙江省,黑河市','heihe',231100,0,1,0,103,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('三明市','三明','福建省,三明市','sanming',350400,0,1,0,104,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('绥化市','绥化','黑龙江省,绥化市','suihua',231200,0,1,0,105,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('大兴安岭地区','大兴安岭','黑龙江省,大兴安岭地区','daxinganling',232700,0,1,0,106,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('上海市','上海','上海市,上海市','shanghai',310100,0,1,0,107,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('泉州市','泉州','福建省,泉州市','quanzhou',350500,0,1,0,108,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('南京市','南京','江苏省,南京市','nanjing',320100,0,1,0,109,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('漳州市','漳州','福建省,漳州市','zhangzhou',350600,0,1,0,110,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('无锡市','无锡','江苏省,无锡市','wuxi',320200,0,1,0,111,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('南平市','南平','福建省,南平市','nanping',350700,0,1,0,112,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('徐州市','徐州','江苏省,徐州市','xuzhou',320300,0,1,0,113,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('常州市','常州','江苏省,常州市','changzhou',320400,0,1,0,114,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('龙岩市','龙岩','福建省,龙岩市','longyan',350800,0,1,0,115,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('苏州市','苏州','江苏省,苏州市','suzhou',320500,0,1,0,116,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('宁德市','宁德','福建省,宁德市','ningde',350900,0,1,0,117,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('南昌市','南昌','江西省,南昌市','nanchang',360100,0,1,0,118,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('景德镇市','景德镇','江西省,景德镇市','jingdezhen',360200,0,1,0,119,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('南通市','南通','江苏省,南通市','nantong',320600,0,1,0,120,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('萍乡市','萍乡','江西省,萍乡市','pingxiang',360300,0,1,0,121,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('连云港市','连云港','江苏省,连云港市','lianyungang',320700,0,1,0,122,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('九江市','九江','江西省,九江市','jiujiang',360400,0,1,0,123,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('淮安市','淮安','江苏省,淮安市','huaian',320800,0,1,0,124,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('盐城市','盐城','江苏省,盐城市','yancheng',320900,0,1,0,125,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('新余市','新余','江西省,新余市','xinyu',360500,0,1,0,126,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('扬州市','扬州','江苏省,扬州市','yangzhou',321000,0,1,0,127,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('鹰潭市','鹰潭','江西省,鹰潭市','yingtan',360600,0,1,0,128,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('赣州市','赣州','江西省,赣州市','ganzhou',360700,0,1,0,129,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('吉安市','吉安','江西省,吉安市','jian',360800,0,1,0,130,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('宜春市','宜春','江西省,宜春市','yichun',360900,0,1,0,131,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('抚州市','抚州','江西省,抚州市','fuzhou',361000,0,1,0,132,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('上饶市','上饶','江西省,上饶市','shangrao',361100,0,1,0,133,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('济南市','济南','山东省,济南市','jinan',370100,0,1,0,134,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('青岛市','青岛','山东省,青岛市','qingdao',370200,0,1,0,135,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('淄博市','淄博','山东省,淄博市','zibo',370300,0,1,0,136,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('广安市','广安','四川省,广安市','guangan',511600,0,1,0,137,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('达州市','达州','四川省,达州市','dazhou',511700,0,1,0,138,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('枣庄市','枣庄','山东省,枣庄市','zaozhuang',370400,0,1,0,139,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('雅安市','雅安','四川省,雅安市','yaan',511800,0,1,0,140,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('东营市','东营','山东省,东营市','dongying',370500,0,1,0,141,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('巴中市','巴中','四川省,巴中市','bazhong',511900,0,1,0,142,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('资阳市','资阳','四川省,资阳市','ziyang',512000,0,1,0,143,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('烟台市','烟台','山东省,烟台市','yantai',370600,0,1,0,144,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('阿坝藏族羌族自治州','阿坝藏族羌族','四川省,阿坝藏族羌族自治州','abazangzuqiangzu',513200,0,1,0,145,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('甘孜藏族自治州','甘孜藏族','四川省,甘孜藏族自治州','ganzizangzu',513300,0,1,0,146,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('潍坊市','潍坊','山东省,潍坊市','weifang',370700,0,1,0,147,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('凉山彝族自治州','凉山彝族','四川省,凉山彝族自治州','liangshanyizu',513400,0,1,0,148,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('贵阳市','贵阳','贵州省,贵阳市','guiyang',520100,0,1,0,149,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('济宁市','济宁','山东省,济宁市','jining',370800,0,1,0,150,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('六盘水市','六盘水','贵州省,六盘水市','liupanshui',520200,0,1,0,151,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('遵义市','遵义','贵州省,遵义市','zunyi',520300,0,1,0,152,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('泰安市','泰安','山东省,泰安市','taian',370900,0,1,0,153,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('安顺市','安顺','贵州省,安顺市','anshun',520400,0,1,0,154,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('毕节市','毕节','贵州省,毕节市','bijie',520500,0,1,0,155,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('威海市','威海','山东省,威海市','weihai',371000,0,1,0,156,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('铜仁市','铜仁','贵州省,铜仁市','tongren',520600,0,1,0,157,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('日照市','日照','山东省,日照市','rizhao',371100,0,1,0,158,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('黔西南布依族苗族自治州','黔西南布依族苗族','贵州省,黔西南布依族苗族自治州','qianxinanbuyizumiaozu',522300,0,1,0,159,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('黔东南苗族侗族自治州','黔东南苗族侗族','贵州省,黔东南苗族侗族自治州','qiandongnanmiaozudongzu',522600,0,1,0,160,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('临沂市','临沂','山东省,临沂市','linyi',371300,0,1,0,161,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('黔南布依族苗族自治州','黔南布依族苗族','贵州省,黔南布依族苗族自治州','qiannanbuyizumiaozu',522700,0,1,0,162,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('德州市','德州','山东省,德州市','dezhou',371400,0,1,0,163,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('昆明市','昆明','云南省,昆明市','kunming',530100,0,1,1,164,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('曲靖市','曲靖','云南省,曲靖市','qujing',530300,0,1,0,165,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('玉溪市','玉溪','云南省,玉溪市','yuxi',530400,0,1,0,166,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('保山市','保山','云南省,保山市','baoshan',530500,0,1,0,167,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('聊城市','聊城','山东省,聊城市','liaocheng',371500,0,1,0,168,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('昭通市','昭通','云南省,昭通市','zhaotong',530600,0,1,0,169,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('丽江市','丽江','云南省,丽江市','lijiang',530700,0,1,0,170,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('普洱市','普洱','云南省,普洱市','puer',530800,0,1,0,171,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('滨州市','滨州','山东省,滨州市','binzhou',371600,0,1,0,172,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('临沧市','临沧','云南省,临沧市','lincang',530900,0,1,0,173,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('菏泽市','菏泽','山东省,菏泽市','heze',371700,0,1,0,174,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('楚雄彝族自治州','楚雄彝族','云南省,楚雄彝族自治州','chuxiongyizu',532300,0,1,0,175,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('红河哈尼族彝族自治州','红河哈尼族彝族','云南省,红河哈尼族彝族自治州','honghehanizuyizu',532500,0,1,0,176,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('郑州市','郑州','河南省,郑州市','zhengzhou',410100,0,1,0,177,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('文山壮族苗族自治州','文山壮族苗族','云南省,文山壮族苗族自治州','wenshanzhuangzumiaozu',532600,0,1,0,178,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('开封市','开封','河南省,开封市','kaifeng',410200,1,1,0,179,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('洛阳市','洛阳','河南省,洛阳市','luoyang',410300,0,1,0,180,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('西双版纳傣族自治州','西双版纳傣族','云南省,西双版纳傣族自治州','xishuangbannadaizu',532800,0,1,0,181,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('大理白族自治州','大理白族','云南省,大理白族自治州','dalibaizu',532900,0,1,0,182,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('平顶山市','平顶山','河南省,平顶山市','pingdingshan',410400,0,1,0,183,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('德宏傣族景颇族自治州','德宏傣族景颇族','云南省,德宏傣族景颇族自治州','dehongdaizujingpozu',533100,0,1,0,184,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('怒江傈僳族自治州','怒江傈僳族','云南省,怒江傈僳族自治州','nujianglisuzu',533300,0,1,0,185,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('安阳市','安阳','河南省,安阳市','anyang',410500,0,1,0,186,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('迪庆藏族自治州','迪庆藏族','云南省,迪庆藏族自治州','diqingzangzu',533400,0,1,0,187,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('鹤壁市','鹤壁','河南省,鹤壁市','hebi',410600,0,1,0,188,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('拉萨市','拉萨','西藏自治区,拉萨市','lasa',540100,0,1,0,189,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('新乡市','新乡','河南省,新乡市','xinxiang',410700,0,1,0,190,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('焦作市','焦作','河南省,焦作市','jiaozuo',410800,0,1,0,191,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('濮阳市','濮阳','河南省,濮阳市','puyang',410900,0,1,0,192,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('许昌市','许昌','河南省,许昌市','xuchang',411000,0,1,0,193,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('漯河市','漯河','河南省,漯河市','luohe',411100,0,1,0,194,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('日喀则市','日喀则','西藏自治区,日喀则市','rikaze',540200,0,1,0,195,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('昌都市','昌都','西藏自治区,昌都市','changdou',540300,0,1,0,196,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('三门峡市','三门峡','河南省,三门峡市','sanmenxia',411200,0,1,0,197,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('林芝市','林芝','西藏自治区,林芝市','linzhi',540400,0,1,0,198,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('山南市','山南','西藏自治区,山南市','shannan',540500,0,1,0,199,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('南阳市','南阳','河南省,南阳市','nanyang',411300,0,1,0,200,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('那曲市','那曲','西藏自治区,那曲市','naqu',540600,0,1,0,201,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('阿里地区','阿里','西藏自治区,阿里地区','ali',542500,0,1,0,202,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('商丘市','商丘','河南省,商丘市','shangqiu',411400,0,1,0,203,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('西安市','西安','陕西省,西安市','xian',610100,0,1,0,204,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('信阳市','信阳','河南省,信阳市','xinyang',411500,0,1,0,205,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('铜川市','铜川','陕西省,铜川市','tongchuan',610200,0,1,0,206,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('周口市','周口','河南省,周口市','zhoukou',411600,0,1,0,207,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('宝鸡市','宝鸡','陕西省,宝鸡市','baoji',610300,0,1,0,208,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('咸阳市','咸阳','陕西省,咸阳市','xianyang',610400,0,1,0,209,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('驻马店市','驻马店','河南省,驻马店市','zhumadian',411700,0,1,0,210,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('渭南市','渭南','陕西省,渭南市','weinan',610500,0,1,0,211,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('延安市','延安','陕西省,延安市','yanan',610600,0,1,0,212,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('省直辖县','省直辖县','河南省,省直辖县','shengzhixiaxian',419000,0,1,0,213,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('汉中市','汉中','陕西省,汉中市','hanzhong',610700,0,1,0,214,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('武汉市','武汉','湖北省,武汉市','wuhan',420100,0,1,0,215,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('黄石市','黄石','湖北省,黄石市','huangshi',420200,0,1,0,216,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('榆林市','榆林','陕西省,榆林市','yulin',610800,0,1,0,217,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('十堰市','十堰','湖北省,十堰市','shiyan',420300,0,1,0,218,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('安康市','安康','陕西省,安康市','ankang',610900,0,1,0,219,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('商洛市','商洛','陕西省,商洛市','shangluo',611000,0,1,0,220,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('宜昌市','宜昌','湖北省,宜昌市','yichang',420500,0,1,0,221,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('兰州市','兰州','甘肃省,兰州市','lanzhou',620100,0,1,0,222,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('襄阳市','襄阳','湖北省,襄阳市','xiangyang',420600,0,1,0,223,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('嘉峪关市','嘉峪关','甘肃省,嘉峪关市','jiayuguan',620200,0,1,0,224,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('鄂州市','鄂州','湖北省,鄂州市','ezhou',420700,0,1,0,225,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('金昌市','金昌','甘肃省,金昌市','jinchang',620300,0,1,0,226,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('白银市','白银','甘肃省,白银市','baiyin',620400,0,1,0,227,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('荆门市','荆门','湖北省,荆门市','jingmen',420800,0,1,0,228,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('天水市','天水','甘肃省,天水市','tianshui',620500,0,1,0,229,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('武威市','武威','甘肃省,武威市','wuwei',620600,0,1,0,230,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('张掖市','张掖','甘肃省,张掖市','zhangye',620700,0,1,0,231,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('孝感市','孝感','湖北省,孝感市','xiaogan',420900,0,1,0,232,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('平凉市','平凉','甘肃省,平凉市','pingliang',620800,0,1,0,233,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('酒泉市','酒泉','甘肃省,酒泉市','jiuquan',620900,0,1,0,234,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('荆州市','荆州','湖北省,荆州市','jingzhou',421000,0,1,0,235,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('庆阳市','庆阳','甘肃省,庆阳市','qingyang',621000,0,1,0,236,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('黄冈市','黄冈','湖北省,黄冈市','huanggang',421100,0,1,0,237,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('定西市','定西','甘肃省,定西市','dingxi',621100,0,1,0,238,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('陇南市','陇南','甘肃省,陇南市','longnan',621200,0,1,0,239,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('咸宁市','咸宁','湖北省,咸宁市','xianning',421200,0,1,0,240,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('临夏回族自治州','临夏回族','甘肃省,临夏回族自治州','linxiahuizu',622900,0,1,0,241,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('甘南藏族自治州','甘南藏族','甘肃省,甘南藏族自治州','gannanzangzu',623000,0,1,0,242,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('随州市','随州','湖北省,随州市','suizhou',421300,0,1,0,243,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('西宁市','西宁','青海省,西宁市','xining',630100,0,1,0,244,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('海东市','海东','青海省,海东市','haidong',630200,0,1,0,245,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('恩施土家族苗族自治州','恩施土家族苗族','湖北省,恩施土家族苗族自治州','enshitujiazumiaozu',422800,0,1,0,246,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('海北藏族自治州','海北藏族','青海省,海北藏族自治州','haibeizangzu',632200,0,1,0,247,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('省直辖县','省直辖县','湖北省,省直辖县','shengzhixiaxian',429000,0,1,0,248,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('黄南藏族自治州','黄南藏族','青海省,黄南藏族自治州','huangnanzangzu',632300,0,1,0,249,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('长沙市','长沙','湖南省,长沙市','changsha',430100,0,1,0,250,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('海南藏族自治州','海南藏族','青海省,海南藏族自治州','hainanzangzu',632500,0,1,0,251,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('株洲市','株洲','湖南省,株洲市','zhuzhou',430200,0,1,0,252,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('湘潭市','湘潭','湖南省,湘潭市','xiangtan',430300,0,1,0,253,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('衡阳市','衡阳','湖南省,衡阳市','hengyang',430400,0,1,0,254,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('邵阳市','邵阳','湖南省,邵阳市','shaoyang',430500,0,1,0,255,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('果洛藏族自治州','果洛藏族','青海省,果洛藏族自治州','guoluozangzu',632600,0,1,0,256,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('岳阳市','岳阳','湖南省,岳阳市','yueyang',430600,0,1,0,257,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('玉树藏族自治州','玉树藏族','青海省,玉树藏族自治州','yushuzangzu',632700,0,1,0,258,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('常德市','常德','湖南省,常德市','changde',430700,0,1,0,259,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('张家界市','张家界','湖南省,张家界市','zhangjiajie',430800,0,1,0,260,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('益阳市','益阳','湖南省,益阳市','yiyang',430900,0,1,0,261,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('郴州市','郴州','湖南省,郴州市','chenzhou',431000,0,1,0,262,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('永州市','永州','湖南省,永州市','yongzhou',431100,0,1,0,263,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('海西蒙古族藏族自治州','海西蒙古族藏族','青海省,海西蒙古族藏族自治州','haiximengguzuzangzu',632800,0,1,0,264,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('怀化市','怀化','湖南省,怀化市','huaihua',431200,0,1,0,265,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('银川市','银川','宁夏回族自治区,银川市','yinchuan',640100,0,1,0,266,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('娄底市','娄底','湖南省,娄底市','loudi',431300,0,1,0,267,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('石嘴山市','石嘴山','宁夏回族自治区,石嘴山市','shizuishan',640200,0,1,0,268,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('湘西土家族苗族自治州','湘西土家族苗族','湖南省,湘西土家族苗族自治州','xiangxitujiazumiaozu',433100,0,1,0,269,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('广州市','广州','广东省,广州市','guangzhou',440100,0,1,0,270,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('吴忠市','吴忠','宁夏回族自治区,吴忠市','wuzhong',640300,0,1,0,271,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('韶关市','韶关','广东省,韶关市','shaoguan',440200,0,1,0,272,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('固原市','固原','宁夏回族自治区,固原市','guyuan',640400,0,1,0,273,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('中卫市','中卫','宁夏回族自治区,中卫市','zhongwei',640500,0,1,0,274,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('深圳市','深圳','广东省,深圳市','shenzhen',440300,0,1,0,275,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('乌鲁木齐市','乌鲁木齐','新疆维吾尔自治区,乌鲁木齐市','wulumuqi',650100,0,1,0,276,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('珠海市','珠海','广东省,珠海市','zhuhai',440400,0,1,0,277,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('克拉玛依市','克拉玛依','新疆维吾尔自治区,克拉玛依市','kelamayi',650200,1,1,0,278,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('吐鲁番市','吐鲁番','新疆维吾尔自治区,吐鲁番市','tulufan',650400,0,1,0,279,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('汕头市','汕头','广东省,汕头市','shantou',440500,0,1,0,280,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('哈密市','哈密','新疆维吾尔自治区,哈密市','hami',650500,0,1,0,281,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('佛山市','佛山','广东省,佛山市','foshan',440600,0,1,0,282,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('昌吉回族自治州','昌吉回族','新疆维吾尔自治区,昌吉回族自治州','changjihuizu',652300,0,1,0,283,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('江门市','江门','广东省,江门市','jiangmen',440700,0,1,0,284,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('博尔塔拉蒙古自治州','博尔塔拉蒙古','新疆维吾尔自治区,博尔塔拉蒙古自治州','boertalamenggu',652700,0,1,0,285,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('巴音郭楞蒙古自治州','巴音郭楞蒙古','新疆维吾尔自治区,巴音郭楞蒙古自治州','bayinguolengmenggu',652800,0,1,0,286,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('阿克苏地区','阿克苏','新疆维吾尔自治区,阿克苏地区','akesu',652900,0,1,0,287,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('湛江市','湛江','广东省,湛江市','zhanjiang',440800,0,1,0,288,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('克孜勒苏柯尔克孜自治州','克孜勒苏柯尔克孜','新疆维吾尔自治区,克孜勒苏柯尔克孜自治州','kezilesukeerkezi',653000,0,1,0,289,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('茂名市','茂名','广东省,茂名市','maoming',440900,0,1,0,290,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('喀什地区','喀什','新疆维吾尔自治区,喀什地区','kashen',653100,0,1,0,291,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('肇庆市','肇庆','广东省,肇庆市','zhaoqing',441200,0,1,0,292,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('惠州市','惠州','广东省,惠州市','huizhou',441300,0,1,0,293,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('梅州市','梅州','广东省,梅州市','meizhou',441400,0,1,0,294,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('汕尾市','汕尾','广东省,汕尾市','shanwei',441500,0,1,0,295,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('和田地区','和田','新疆维吾尔自治区,和田地区','hetian',653200,0,1,0,296,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('伊犁哈萨克自治州','伊犁哈萨克','新疆维吾尔自治区,伊犁哈萨克自治州','yilihasake',654000,0,1,0,297,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('河源市','河源','广东省,河源市','heyuan',441600,0,1,0,298,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('塔城地区','塔城','新疆维吾尔自治区,塔城地区','tacheng',654200,0,1,0,299,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('阳江市','阳江','广东省,阳江市','yangjiang',441700,0,1,0,300,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('阿勒泰地区','阿勒泰','新疆维吾尔自治区,阿勒泰地区','aletai',654300,0,1,0,301,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('自治区直辖县级行政区划','自治区直辖县级行政区划','新疆维吾尔自治区,自治区直辖县级行政区划','zizhiquzhixiaxianjixingzhengquhua',659000,0,1,0,302,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('台北市','台北','台湾省,台北市','taibei',710100,0,1,0,303,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('清远市','清远','广东省,清远市','qingyuan',441800,0,1,0,304,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('高雄市','高雄','台湾省,高雄市','gaoxiong',710200,0,1,0,305,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('东莞市','东莞','广东省,东莞市','dongguan',441900,0,1,0,306,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('台南市','台南','台湾省,台南市','tainan',710300,0,1,0,307,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('台中市','台中','台湾省,台中市','taizhong',710400,0,1,0,308,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('中山市','中山','广东省,中山市','zhongshan',442000,0,1,0,309,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('金门县','金门县','台湾省,金门县','jinmenxian',710500,0,1,0,310,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('南投县','南投县','台湾省,南投县','nantouxian',710600,0,1,0,311,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('潮州市','潮州','广东省,潮州市','chaozhou',445100,0,1,0,312,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('基隆市','基隆','台湾省,基隆市','jilong',710700,0,1,0,313,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('新竹市','新竹','台湾省,新竹市','xinzhu',710800,0,1,0,314,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('揭阳市','揭阳','广东省,揭阳市','jieyang',445200,0,1,0,315,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('嘉义市','嘉义','台湾省,嘉义市','jiayi',710900,0,1,0,316,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('云浮市','云浮','广东省,云浮市','yunfu',445300,0,1,0,317,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('新北市','新北','台湾省,新北市','xinbei',711100,0,1,0,318,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('南宁市','南宁','广西壮族自治区,南宁市','nanning',450100,0,1,0,319,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('宜兰县','宜兰县','台湾省,宜兰县','yilanxian',711200,0,1,0,320,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('柳州市','柳州','广西壮族自治区,柳州市','liuzhou',450200,0,1,0,321,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('桂林市','桂林','广西壮族自治区,桂林市','guilin',450300,0,1,0,322,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('新竹县','新竹县','台湾省,新竹县','xinzhuxian',711300,0,1,0,323,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('桃园市','桃园','台湾省,桃园市','taoyuan',711400,0,1,0,324,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('梧州市','梧州','广西壮族自治区,梧州市','wuzhou',450400,0,1,0,325,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('苗栗县','苗栗县','台湾省,苗栗县','miaolixian',711500,0,1,0,326,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('彰化县','彰化县','台湾省,彰化县','zhanghuaxian',711700,0,1,0,327,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('北海市','北海','广西壮族自治区,北海市','beihai',450500,0,1,0,328,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('嘉义县','嘉义县','台湾省,嘉义县','jiayixian',711900,0,1,0,329,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('防城港市','防城港','广西壮族自治区,防城港市','fangchenggang',450600,0,1,0,330,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('云林县','云林县','台湾省,云林县','yunlinxian',712100,0,1,0,331,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('钦州市','钦州','广西壮族自治区,钦州市','qinzhou',450700,0,1,0,332,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('屏东县','屏东县','台湾省,屏东县','pingdongxian',712400,0,1,0,333,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('贵港市','贵港','广西壮族自治区,贵港市','guigang',450800,0,1,0,334,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('台东县','台东县','台湾省,台东县','taidongxian',712500,0,1,0,335,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('玉林市','玉林','广西壮族自治区,玉林市','yulin',450900,0,1,0,336,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('百色市','百色','广西壮族自治区,百色市','baise',451000,0,1,0,337,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('花莲县','花莲县','台湾省,花莲县','hualianxian',712600,0,1,0,338,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('贺州市','贺州','广西壮族自治区,贺州市','hezhou',451100,0,1,0,339,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('澎湖县','澎湖县','台湾省,澎湖县','penghuxian',712700,0,1,0,340,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('河池市','河池','广西壮族自治区,河池市','hechi',451200,0,1,0,341,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('连江县','连江县','台湾省,连江县','lianjiangxian',712800,0,1,0,342,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('来宾市','来宾','广西壮族自治区,来宾市','laibin',451300,0,1,0,343,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('香港岛','香港岛','香港特别行政区,香港岛','xianggangdao',810100,0,1,0,344,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('崇左市','崇左','广西壮族自治区,崇左市','chongzuo',451400,0,1,0,345,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('九龙','九龙','香港特别行政区,九龙','jiulong',810200,0,1,0,346,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('新界','新界','香港特别行政区,新界','xinjie',810300,0,1,0,347,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('海口市','海口','海南省,海口市','haikou',460100,0,1,0,348,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('澳门半岛','澳门半岛','澳门特别行政区,澳门半岛','aomenbandao',820100,0,1,0,349,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('三亚市','三亚','海南省,三亚市','sanya',460200,0,1,0,350,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('离岛','离岛','澳门特别行政区,离岛','lidao',820200,0,1,0,351,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('三沙市','三沙','海南省,三沙市','sansha',460300,0,1,0,352,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('儋州市','儋州','海南省,儋州市','danzhou',460400,0,1,0,353,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('省直辖县','省直辖县','海南省,省直辖县','shengzhixiaxian',469000,0,1,0,354,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('重庆市','重庆','重庆市,重庆市','chongqing',500100,0,1,0,355,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('县','县','重庆市,县','xian',500200,0,1,0,356,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('成都市','成都','四川省,成都市','chengdu',510100,0,1,0,357,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('自贡市','自贡','四川省,自贡市','zigong',510300,0,1,0,358,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('攀枝花市','攀枝花','四川省,攀枝花市','panzhihua',510400,0,1,0,359,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('泸州市','泸州','四川省,泸州市','luzhou',510500,0,1,0,360,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('德阳市','德阳','四川省,德阳市','deyang',510600,0,1,0,361,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('绵阳市','绵阳','四川省,绵阳市','mianyang',510700,0,1,0,362,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('广元市','广元','四川省,广元市','guangyuan',510800,0,1,0,363,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('遂宁市','遂宁','四川省,遂宁市','suining',510900,0,1,0,364,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('内江市','内江','四川省,内江市','neijiang',511000,0,1,0,365,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('乐山市','乐山','四川省,乐山市','leshan',511100,0,1,0,366,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('南充市','南充','四川省,南充市','nanchong',511300,0,1,0,367,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('眉山市','眉山','四川省,眉山市','meishan',511400,0,1,0,368,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
INSERT INTO `sourcebuild-geo-city` VALUES ('宜宾市','宜宾','四川省,宜宾市','yibin',511500,0,1,0,369,'2026-09-24 09:56:10.000','2026-09-24 13:19:28.000',NULL);
/*!40000 ALTER TABLE `sourcebuild-geo-city` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-dept`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-dept` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `number` int NOT NULL COMMENT '排序',
  `tenant_id` varchar(6) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `dept_name` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `dept_number` varchar(16) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `tel` varchar(22) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `person_charge_id` bigint DEFAULT NULL COMMENT '部门负责人id',
  `parent_id` bigint DEFAULT NULL COMMENT '上级部门',
  `status` tinyint NOT NULL COMMENT '状态 1:正常 2:停用',
  PRIMARY KEY (`id`),
  KEY `idx_dept_deleted_at` (`deleted_at`)
) ENGINE=InnoDB AUTO_INCREMENT=12 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-dept` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-dept` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-dept` VALUES (4,'2026-02-02 22:08:38.683','2026-02-03 02:56:15.761',NULL,2,'000000','市场部','','',0,0,1);
INSERT INTO `sourcebuild-geo-dept` VALUES (10,'2026-05-14 11:08:16.323','2026-05-14 11:08:16.323',NULL,1,'000000','市场营销','','',0,4,1);
INSERT INTO `sourcebuild-geo-dept` VALUES (11,'2026-07-17 14:53:10.274','2026-07-17 14:53:10.274',NULL,1,'000000','运营部','','',0,0,1);
/*!40000 ALTER TABLE `sourcebuild-geo-dept` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-dept-member`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-dept-member` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `dept_id` bigint unsigned DEFAULT NULL COMMENT '部门ID',
  `tenant_id` varchar(6) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `name` varchar(16) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `id_card` varchar(18) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `number` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `user_id` bigint NOT NULL COMMENT '所属用户Id',
  `phone` varchar(11) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_dept_member_deleted_at` (`deleted_at`),
  KEY `fk_dept_member_dept` (`dept_id`),
  CONSTRAINT `fk_dept_member_dept` FOREIGN KEY (`dept_id`) REFERENCES `sourcebuild-geo-dept` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=15 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-dept-member` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-dept-member` DISABLE KEYS */;
/*!40000 ALTER TABLE `sourcebuild-geo-dept-member` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-login-device-manage`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-login-device-manage` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `user_id` bigint unsigned DEFAULT NULL,
  `device_id` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `device_name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `login_count` bigint NOT NULL COMMENT '登录次数',
  PRIMARY KEY (`id`),
  KEY `idx_login_device_manage_deleted_at` (`deleted_at`),
  KEY `fk_login_device_manage_user` (`user_id`),
  CONSTRAINT `fk_login_device_manage_user` FOREIGN KEY (`user_id`) REFERENCES `sourcebuild-geo-user` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-login-device-manage` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-login-device-manage` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-login-device-manage` VALUES (1,'2026-12-02 13:35:12.419','2026-12-02 15:09:52.715',NULL,1,'70c57b37','macOS Google Chrome/158.0.0.0',2);
INSERT INTO `sourcebuild-geo-login-device-manage` VALUES (2,'2026-12-03 15:05:13.098','2026-12-03 15:05:13.098',NULL,2,'70c57b37','macOS Google Chrome/158.0.0.0',1);
INSERT INTO `sourcebuild-geo-login-device-manage` VALUES (3,'2026-12-07 15:38:43.122','2026-12-07 15:38:43.122',NULL,2,'097ab181','macOS Google Chrome/158.0.0.0',1);
INSERT INTO `sourcebuild-geo-login-device-manage` VALUES (4,'2026-12-07 16:27:25.400','2026-12-07 16:27:25.400',NULL,16,'097ab181','macOS Google Chrome/158.0.0.0',1);
/*!40000 ALTER TABLE `sourcebuild-geo-login-device-manage` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-login-record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-login-record` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `user_id` bigint unsigned DEFAULT NULL,
  `place` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `ip` varchar(15) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `device_id` bigint NOT NULL COMMENT '登录设备ID(设备管理表ID)',
  `login_method` varchar(16) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `device_type` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_login_record_deleted_at` (`deleted_at`),
  KEY `fk_login_record_user` (`user_id`),
  CONSTRAINT `fk_login_record_user` FOREIGN KEY (`user_id`) REFERENCES `sourcebuild-geo-user` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=6 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-login-record` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-login-record` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-login-record` VALUES (1,'2026-12-02 13:35:12.546','2026-12-02 13:35:12.546',NULL,1,'未知','::1',1,'ADMIN','WEB');
INSERT INTO `sourcebuild-geo-login-record` VALUES (2,'2026-12-02 15:09:52.830','2026-12-02 15:09:52.830',NULL,1,'未知','::1',1,'ADMIN','WEB');
INSERT INTO `sourcebuild-geo-login-record` VALUES (3,'2026-12-03 15:05:13.230','2026-12-03 15:05:13.230',NULL,2,'未知','::1',2,'ADMIN','WEB');
INSERT INTO `sourcebuild-geo-login-record` VALUES (4,'2026-12-07 15:38:43.261','2026-12-07 15:38:43.261',NULL,2,'未知','::1',3,'ADMIN','WEB');
INSERT INTO `sourcebuild-geo-login-record` VALUES (5,'2026-12-07 16:27:25.535','2026-12-07 16:27:25.535',NULL,16,'未知','::1',4,'ADMIN','WEB');
/*!40000 ALTER TABLE `sourcebuild-geo-login-record` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-redemption-code`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-redemption-code` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `tenant_id` varchar(6) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `creator_user_id` bigint NOT NULL,
  `code` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `amount` decimal(10,2) NOT NULL,
  `exchanged_user_id` bigint DEFAULT NULL,
  `exchanged_at` datetime DEFAULT NULL,
  `remark` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `status` tinyint NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_redemption_code_code` (`code`),
  KEY `idx_redemption_code_deleted_at` (`deleted_at`),
  KEY `idx_tenant_status` (`tenant_id`,`status`)
) ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-redemption-code` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-redemption-code` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-redemption-code` VALUES (3,'2026-12-03 15:16:40.756','2026-12-03 15:16:40.756',NULL,'000000',2,'VKa6GqV1QbSEmPYu3zE2QA',1000.00,0,NULL,'',0);
/*!40000 ALTER TABLE `sourcebuild-geo-redemption-code` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-site-build-storage-charge`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-site-build-storage-charge` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `tenant_id` varchar(6) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '租户id',
  `user_id` bigint NOT NULL COMMENT '用户id',
  `build_id` bigint NOT NULL COMMENT '构建id',
  `storage_key` varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '对象存储key',
  `size_bytes` bigint NOT NULL COMMENT '实际字节数',
  `operation_id` varchar(160) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '幂等操作id',
  `status` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'charged' COMMENT '记账状态',
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_site_build_storage_charge_operation_id` (`operation_id`),
  KEY `idx_site_build_storage_charge_deleted_at` (`deleted_at`),
  KEY `idx_site_build_storage_charge_owner` (`tenant_id`,`user_id`,`build_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-site-build-storage-charge` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-site-build-storage-charge` DISABLE KEYS */;
/*!40000 ALTER TABLE `sourcebuild-geo-site-build-storage-charge` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-site-content-storage-charge`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-site-content-storage-charge` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `tenant_id` varchar(6) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '租户ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `project_id` bigint NOT NULL COMMENT '站点项目ID',
  `storage_key` varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '对象存储键',
  `size_bytes` bigint NOT NULL DEFAULT '0' COMMENT '实际字节数',
  `operation_id` varchar(160) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '幂等操作ID',
  `status` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '容量状态(charged已记账/released已释放)',
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_site_content_storage_charge_operation_id` (`operation_id`),
  KEY `idx_site_content_storage_charge_deleted_at` (`deleted_at`),
  KEY `idx_site_content_storage_charge_tenant_id` (`tenant_id`),
  KEY `idx_site_content_storage_charge_user_id` (`user_id`),
  KEY `idx_site_content_storage_charge_project_id` (`project_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-site-content-storage-charge` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-site-content-storage-charge` DISABLE KEYS */;
/*!40000 ALTER TABLE `sourcebuild-geo-site-content-storage-charge` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-tenant`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-tenant` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `user_id` bigint unsigned DEFAULT NULL,
  `tenant_id` varchar(6) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '租户id(6位数)',
  `tenant_name` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `contact_user_name` varchar(16) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `contact_phone` varchar(11) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `company_name` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `license_number` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `address` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `account_count` smallint NOT NULL DEFAULT '0' COMMENT '限制账号数量',
  `domain` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `remark` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态 0:启用 1:禁用 2:锁定(租户管理员无法登录,触发条件可能是密码输入错误次数过多) 3:租户已注销',
  `expire_time` datetime DEFAULT NULL COMMENT '到期时间 为空表示永久有效',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uni_tenant_tenant_id` (`tenant_id`),
  KEY `idx_tenant_deleted_at` (`deleted_at`),
  KEY `fk_tenant_user` (`user_id`),
  CONSTRAINT `fk_tenant_user` FOREIGN KEY (`user_id`) REFERENCES `sourcebuild-geo-user` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-tenant` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-tenant` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-tenant` VALUES (1,'2025-11-20 23:09:57.566','2025-11-20 23:09:57.566',NULL,2,'000000','源构互联','顾大爷','13333333333','昆明源构互联科技有限公司','91530111MAD1BLMP3Q','云南省昆明市官渡区',0,'','',0,NULL);
/*!40000 ALTER TABLE `sourcebuild-geo-tenant` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-tenant-account`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-tenant-account` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `user_id` bigint unsigned DEFAULT NULL,
  `tenant_id` varchar(6) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '租户id(6位数)',
  `balance` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '可用算力',
  `total_recharge` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '累计充值(算力)',
  `total_consume` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '累计消费(算力)',
  `total_withdraw` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '累计提现',
  `version` bigint NOT NULL DEFAULT '0' COMMENT '乐观锁版本号',
  `withdraw_amount` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '提现中金额',
  `freeze_amount` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '冻结算力(不可用,卡密/提现等占用)',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uni_tenant_account_tenant_id` (`tenant_id`),
  UNIQUE KEY `uni_tenant_account_user_id` (`user_id`),
  KEY `idx_tenant_account_deleted_at` (`deleted_at`),
  CONSTRAINT `fk_tenant_account_user` FOREIGN KEY (`user_id`) REFERENCES `sourcebuild-geo-user` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-tenant-account` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-tenant-account` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-tenant-account` VALUES (1,'2026-04-30 10:00:19.246','2026-12-03 15:16:40.697',NULL,2,'000000',67600.00,10110050.00,10030100.00,0.00,229,0.00,9200.00);
/*!40000 ALTER TABLE `sourcebuild-geo-tenant-account` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-tenant-account-record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-tenant-account-record` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `tenant_id` varchar(6) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '租户id(6位数)',
  `tenant_account` bigint NOT NULL COMMENT '账户ID',
  `record_on` bigint NOT NULL COMMENT '流水单号',
  `operator_id` bigint NOT NULL COMMENT '操作人用户ID',
  `operator_role` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '操作人角色(master_tenant/tenant/admin)',
  `account_type` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '账户类型:balance',
  `subject` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '交易主题',
  `before_balance` decimal(10,2) NOT NULL COMMENT '交易前算力',
  `amount` decimal(10,2) NOT NULL COMMENT '变动金额(正=入 负=出)',
  `after_balance` decimal(10,2) NOT NULL COMMENT '交易后算力',
  `biz_type` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '业务类型(关联其他微服务业务)',
  `biz_id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '业务ID',
  `target_tenant_id` varchar(6) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '对方租户ID',
  `status_text` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '状态文本(成功/失败/处理中)',
  `remarks` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '备注',
  `type` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '流水类型(recharge/consume/withdraw等)',
  `operation_id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '幂等操作id',
  `before_freeze_amount` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '交易前冻结算力',
  `after_freeze_amount` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '交易后冻结算力',
  PRIMARY KEY (`id`),
  KEY `idx_tenant_account_record_deleted_at` (`deleted_at`),
  KEY `idx_tenant_account_record_tenant_id` (`tenant_id`),
  KEY `idx_tenant_account_record_operation_id` (`operation_id`)
) ENGINE=InnoDB AUTO_INCREMENT=8 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-tenant-account-record` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-tenant-account-record` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-tenant-account-record` VALUES (3,'2026-12-03 15:16:40.817','2026-12-03 15:16:40.817',NULL,'000000',1,865532382557843456,2,'tenant','balance','生成卡密1张',68600.00,-1000.00,67600.00,'redemption_code','','','成功','','card_freeze','',0.00,0.00);
/*!40000 ALTER TABLE `sourcebuild-geo-tenant-account-record` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-tenant-pricing`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-tenant-pricing` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `user_id` bigint unsigned DEFAULT NULL,
  `tenant_id` varchar(6) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '租户id(6位数)',
  `ai_diagnose_task_price` decimal(10,2) DEFAULT NULL COMMENT 'AI诊断任务单次消费金额，单位:算力，不含优化建议',
  `ai_diagnose_task_optimize_price` decimal(10,2) DEFAULT NULL COMMENT 'AI诊断任务优化建议金额，单位:算力',
  `ai_distillation_extension_price` decimal(10,2) DEFAULT NULL COMMENT 'AI蒸馏拓展单次消费金额，单位:算力',
  `ai_creation_base_price` decimal(10,2) DEFAULT NULL COMMENT 'AI创作起始价，单位:算力',
  `ai_creation_per_article_price` decimal(10,2) DEFAULT NULL COMMENT 'AI创作每篇文章价格，单位:算力',
  `site_build_base_price` decimal(10,2) DEFAULT NULL COMMENT 'AI建站发布基础价，单位:算力',
  `site_build_extra_page_price` decimal(10,2) DEFAULT NULL COMMENT 'AI建站超页单价，单位:算力',
  `site_build_free_pages` decimal(10,2) DEFAULT NULL COMMENT 'AI建站发布包含页数',
  `site_refinement_page_price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT 'AI建站页面完善单页价格，单位:算力',
  `seo_diagnose_task_price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT 'SEO检测每个平台单次算力',
  `special_diagnose_task_price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '专项诊断每个关键词每个平台的算力',
  PRIMARY KEY (`id`),
  KEY `idx_tenant_pricing_deleted_at` (`deleted_at`),
  KEY `fk_tenant_pricing_user` (`user_id`),
  CONSTRAINT `fk_tenant_pricing_user` FOREIGN KEY (`user_id`) REFERENCES `sourcebuild-geo-user` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-tenant-pricing` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-tenant-pricing` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-tenant-pricing` VALUES (1,'2026-05-20 10:17:27.321','2026-11-26 22:58:25.868',NULL,2,'000000',1300.00,300.00,50.00,1000.00,100.00,500.00,100.00,5.00,100.00,500.00,400.00);
/*!40000 ALTER TABLE `sourcebuild-geo-tenant-pricing` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-user`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-user` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `nick_name` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '昵称',
  `gender` tinyint NOT NULL DEFAULT '0' COMMENT '性别 0:未知 1:女 2:男',
  `birth_year` bigint DEFAULT NULL COMMENT '出生-年',
  `birth_month` bigint DEFAULT NULL COMMENT '出生-月',
  `birth_day` bigint DEFAULT NULL COMMENT '出生-日',
  `province` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '地址-省',
  `city` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '地址-市',
  `area` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '地址-区',
  `platform_id` varchar(22) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '平台id',
  `tenant_id` varchar(6) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '租户id(6位数) 普通用户为空',
  `avatar` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '头像',
  `roles` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '角色(多个角色逗号分隔)',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态 0:启用 1:禁用(查禁用表) 2:用户已注销 3:锁定 4:账户未绑定任何部门成员',
  `identification` tinyint NOT NULL DEFAULT '0' COMMENT '实名认证 0:无 1:已实名',
  `last_login` datetime DEFAULT NULL COMMENT '最后登录时间',
  `exp` bigint DEFAULT NULL COMMENT '账号过期时间',
  PRIMARY KEY (`id`),
  KEY `idx_user_deleted_at` (`deleted_at`)
) ENGINE=InnoDB AUTO_INCREMENT=20 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-user` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-user` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-user` VALUES (1,'2025-11-20 22:52:21.949','2026-12-02 15:09:53.025',NULL,'超级管理员',0,0,0,0,'','','','1','','','root',0,1,'2026-12-02 15:09:53',NULL);
INSERT INTO `sourcebuild-geo-user` VALUES (2,'2025-11-20 23:09:57.263','2026-12-07 15:38:43.544',NULL,'源构互联',0,0,0,0,'','','','1728668872963452928','000000','','superTenant',0,0,'2026-12-07 15:38:44',NULL);
INSERT INTO `sourcebuild-geo-user` VALUES (16,'2026-05-22 11:34:58.180','2026-12-07 16:27:25.853',NULL,'用户_8413116',0,0,0,0,'','','','3794810953549885440','000000','','',0,0,'2026-12-07 16:27:26',0);
INSERT INTO `sourcebuild-geo-user` VALUES (17,'2026-06-21 20:44:35.494','2026-07-20 22:22:21.361',NULL,'dj',0,0,0,0,'','','','3805820906389573632','000000','','',0,0,'2026-07-20 22:22:21',0);
/*!40000 ALTER TABLE `sourcebuild-geo-user` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-user-account`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-user-account` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `user_id` bigint unsigned DEFAULT NULL,
  `tenant_id` varchar(6) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '租户id(6位数)',
  `income` decimal(10,2) NOT NULL COMMENT '总收入',
  `outcome` decimal(10,2) NOT NULL COMMENT '总支出',
  `balance` decimal(10,2) NOT NULL COMMENT '可用算力',
  `freeze_amount` decimal(10,2) NOT NULL COMMENT '冻结/不可用金额',
  `withdraw_amount` decimal(10,2) NOT NULL COMMENT '提现中金额',
  `min_withdraw_amount` decimal(10,2) NOT NULL COMMENT '最低提现金额',
  `version` bigint NOT NULL DEFAULT '0' COMMENT '乐观锁版本号',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uni_user_account_user_id` (`user_id`),
  KEY `idx_user_account_deleted_at` (`deleted_at`),
  CONSTRAINT `fk_user_account_user` FOREIGN KEY (`user_id`) REFERENCES `sourcebuild-geo-user` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=7 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-user-account` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-user-account` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-user-account` VALUES (3,'2026-05-22 11:34:58.379','2026-12-08 00:32:53.631',NULL,16,'000000',9903100.00,86651.02,9785522.84,30916.14,0.00,1.00,890);
INSERT INTO `sourcebuild-geo-user-account` VALUES (4,'2026-06-21 20:44:35.705','2026-06-29 01:54:18.955',NULL,17,'000000',100000.00,9995.00,90005.00,0.00,0.00,100.00,6);
/*!40000 ALTER TABLE `sourcebuild-geo-user-account` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-user-account-record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-user-account-record` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `user_id` bigint unsigned NOT NULL COMMENT '用户ID',
  `user_account_id` bigint unsigned NOT NULL COMMENT '账户ID',
  `tenant_id` varchar(6) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '租户id(6位数)',
  `record_on` bigint NOT NULL COMMENT '流水单号',
  `distributed_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '分布式ID(分布式事务时有值)',
  `subject` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '交易主题',
  `before_balance` double DEFAULT NULL,
  `amount` decimal(10,2) NOT NULL COMMENT '变动的金额(正负数)',
  `after_balance` decimal(10,2) NOT NULL COMMENT '交易后算力',
  `biz_type` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '业务类型',
  `biz_id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '业务id',
  `type` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '类型',
  `status_text` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '状态字符串 例如:支付成功、支付取消等',
  `remarks` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '备注',
  `operation_id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '幂等操作id',
  `before_freeze_amount` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '交易前冻结算力',
  `after_freeze_amount` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '交易后冻结算力',
  PRIMARY KEY (`id`),
  KEY `idx_user_account_record_deleted_at` (`deleted_at`),
  KEY `fk_user_account_record_user` (`user_id`),
  KEY `fk_user_account_record_user_account` (`user_account_id`),
  KEY `idx_user_account_record_operation_id` (`operation_id`),
  CONSTRAINT `fk_user_account_record_user` FOREIGN KEY (`user_id`) REFERENCES `sourcebuild-geo-user` (`id`),
  CONSTRAINT `fk_user_account_record_user_account` FOREIGN KEY (`user_account_id`) REFERENCES `sourcebuild-geo-user-account` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-user-account-record` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-user-account-record` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-user-account-record` VALUES (2,'2026-12-08 00:30:30.627','2026-12-08 00:30:30.627',NULL,16,3,'000000',867121310054387712,'','AI创作任务-GEO生成式引擎优化 12-8',9786622.84,-1100.00,9785522.84,'ai_creation_task','18','pre_deduct','算力预扣款','','',0.00,0.00);
INSERT INTO `sourcebuild-geo-user-account-record` VALUES (3,'2026-12-08 00:30:59.219','2026-12-08 00:30:59.219',NULL,16,3,'000000',867121429910818816,'','AI创作单篇-GEO生成式引擎优化 12-8',9785522.84,-1000.00,9785522.84,'ai_creation_task','18:0','deduct_frozen','算力扣除成功','','',0.00,0.00);
INSERT INTO `sourcebuild-geo-user-account-record` VALUES (4,'2026-12-08 00:32:53.697','2026-12-08 00:32:53.697',NULL,16,3,'000000',867121910141849600,'','AI创作单篇-GEO生成式引擎优化 12-8',9785522.84,-100.00,9785522.84,'ai_creation_task','18:1','deduct_frozen','算力扣除成功','','',0.00,0.00);
/*!40000 ALTER TABLE `sourcebuild-geo-user-account-record` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-user-auth`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-user-auth` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `user_id` bigint unsigned DEFAULT NULL,
  `identifier` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '授权标识,如手机号/邮箱/openid',
  `credential` varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '授权凭证,如密码/token',
  `identity_type` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '授权类型',
  `subscription` tinyint DEFAULT NULL COMMENT '是否已订阅 NULL:未知 1:订阅中 2:订阅已取消 如果是微信公众号,那就是用户是否关注了公众号',
  `tenant_id` varchar(6) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '租户id(6位数)',
  PRIMARY KEY (`id`),
  KEY `idx_user_auth_deleted_at` (`deleted_at`),
  KEY `fk_user_auth_user` (`user_id`),
  CONSTRAINT `fk_user_auth_user` FOREIGN KEY (`user_id`) REFERENCES `sourcebuild-geo-user` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=40 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-user-auth` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-user-auth` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-user-auth` VALUES (1,'2025-11-20 22:52:22.147','2025-11-20 22:52:22.147',NULL,1,'admin','$2a$10$fM3rxIfhwDYUyEYrXb2NOuWgcS.UrsPUNjmGPoHVpQihPPSwQBGLC','ADMIN',0,NULL);
INSERT INTO `sourcebuild-geo-user-auth` VALUES (2,'2025-11-20 23:09:57.460','2025-11-20 23:09:57.460',NULL,2,'13666666666','$2a$10$hljJw0D.9T8WyfYmFgS.Beg99zf2elKMzTjq/WldcTrlW7KWTtuEm','TENANT',0,'000000');
INSERT INTO `sourcebuild-geo-user-auth` VALUES (31,'2026-05-22 11:34:58.280','2026-05-22 13:34:56.100',NULL,16,'13888888888','$2a$10$hwpZu6FEHTt18U4m/pfktOZOhlxUwLiEpcDrONr7pez3iEr2fx3HC','TENANT',0,'000000');
INSERT INTO `sourcebuild-geo-user-auth` VALUES (32,'2026-06-21 20:44:35.599','2026-06-21 20:44:35.599',NULL,17,'12222222222','$2a$10$wmJjAZbKkXoV5rm/LRKROOgq.RrSKAyt9VBVL875cjnU3RKEzIfKe','TENANT',0,'000000');
/*!40000 ALTER TABLE `sourcebuild-geo-user-auth` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-user-cloud-folder`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-user-cloud-folder` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `tenant_id` varchar(6) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '租户id',
  `user_id` bigint NOT NULL COMMENT '用户id',
  `parent_id` bigint NOT NULL DEFAULT '0' COMMENT '上级id',
  `key` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '对应对象存储中该级别的目录名称',
  `label` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '文件夹名称',
  `sort` bigint NOT NULL COMMENT '排序',
  PRIMARY KEY (`id`),
  KEY `idx_user_cloud_folder_deleted_at` (`deleted_at`),
  KEY `idx_user_parent` (`tenant_id`,`user_id`,`parent_id`)
) ENGINE=InnoDB AUTO_INCREMENT=18 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-user-cloud-folder` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-user-cloud-folder` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-user-cloud-folder` VALUES (8,'2026-06-29 01:54:19.170','2026-06-29 01:54:19.170',NULL,'000000',17,0,'default','默认空间',0);
INSERT INTO `sourcebuild-geo-user-cloud-folder` VALUES (9,'2026-06-29 01:58:07.514','2026-06-29 01:58:07.514',NULL,'000000',17,0,'test','test',0);
INSERT INTO `sourcebuild-geo-user-cloud-folder` VALUES (10,'2026-06-29 01:58:42.071','2026-06-29 01:58:42.071',NULL,'000000',17,0,'test1','木路',0);
INSERT INTO `sourcebuild-geo-user-cloud-folder` VALUES (13,'2026-07-02 10:05:35.084','2026-07-02 10:05:35.084',NULL,'000000',16,0,'default','默认空间',0);
INSERT INTO `sourcebuild-geo-user-cloud-folder` VALUES (14,'2026-07-05 21:10:07.951','2026-07-05 21:10:07.951',NULL,'000000',17,9,'123123','1231',0);
INSERT INTO `sourcebuild-geo-user-cloud-folder` VALUES (15,'2026-07-05 22:07:41.042','2026-07-05 22:07:41.042',NULL,'000000',17,14,'1231231','1231231',0);
INSERT INTO `sourcebuild-geo-user-cloud-folder` VALUES (16,'2026-07-08 13:56:21.348','2026-07-08 13:56:21.348',NULL,'000000',16,13,'xiang-mu-1','项目1',0);
INSERT INTO `sourcebuild-geo-user-cloud-folder` VALUES (17,'2026-09-13 15:13:27.883','2026-09-13 15:13:27.883',NULL,'000000',16,13,'xiao-hong-shu','小红书',0);
/*!40000 ALTER TABLE `sourcebuild-geo-user-cloud-folder` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-user-setting`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-user-setting` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `user_id` bigint unsigned DEFAULT NULL,
  `tenant_id` varchar(6) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '租户id(6位数)',
  `a_idiagnose_max_concurrent` tinyint NOT NULL DEFAULT '5' COMMENT 'AI诊断任务最大并发数量',
  `cloud_storage_quota` bigint NOT NULL COMMENT '云空间容量(字节)',
  `cloud_storage_used` bigint NOT NULL COMMENT '云空间已使用(字节)',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uni_user_setting_user_id` (`user_id`),
  KEY `idx_user_setting_deleted_at` (`deleted_at`),
  CONSTRAINT `fk_user_setting_user` FOREIGN KEY (`user_id`) REFERENCES `sourcebuild-geo-user` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=7 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-user-setting` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-user-setting` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-user-setting` VALUES (3,'2026-05-22 11:34:58.480','2026-07-02 10:05:35.179',NULL,16,'000000',5,3221225472,441186161);
INSERT INTO `sourcebuild-geo-user-setting` VALUES (4,'2026-06-21 20:44:35.810','2026-06-29 01:54:19.276',NULL,17,'000000',5,3221225472,54438);
/*!40000 ALTER TABLE `sourcebuild-geo-user-setting` ENABLE KEYS */;
UNLOCK TABLES;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

