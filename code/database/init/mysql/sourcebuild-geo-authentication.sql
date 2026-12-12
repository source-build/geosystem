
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
DROP TABLE IF EXISTS `api_rules`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `api_rules` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `ptype` varchar(50) DEFAULT NULL,
  `v0` varchar(100) DEFAULT NULL,
  `v1` varchar(100) DEFAULT NULL,
  `v2` varchar(100) DEFAULT NULL,
  `v3` varchar(100) DEFAULT NULL,
  `v4` varchar(100) DEFAULT NULL,
  `v5` varchar(100) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `unique_index` (`ptype`,`v0`,`v1`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `api_rules` WRITE;
/*!40000 ALTER TABLE `api_rules` DISABLE KEYS */;
/*!40000 ALTER TABLE `api_rules` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-api-resources`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-api-resources` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `mode` tinyint NOT NULL COMMENT '类型 1-资源 2-目录',
  `parent_id` bigint NOT NULL COMMENT '父级id',
  `resource` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '资源',
  `describe` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '描述',
  `method` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '请求方法 可为*',
  `type` tinyint NOT NULL COMMENT '类型 1-私有 2-公开',
  PRIMARY KEY (`id`),
  UNIQUE KEY `resource` (`resource`),
  KEY `idx_api_resources_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-api-resources` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-api-resources` DISABLE KEYS */;
/*!40000 ALTER TABLE `sourcebuild-geo-api-resources` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-api-rules`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-api-rules` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `ptype` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `v0` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `v1` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `v2` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `v3` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `v4` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `v5` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `unique_index` (`ptype`,`v0`,`v1`)
) ENGINE=InnoDB AUTO_INCREMENT=495 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-api-rules` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-api-rules` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-api-rules` VALUES (194,'p','tenant','QuerySystemRoleOptions','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (195,'p','tenant','QuerySystemFixedRoles','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (196,'g','12','tenant','','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (197,'p','tenant','QueryUserSystemMenuList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (199,'p','tenant','QueryDeptOptions','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (200,'p','tenant','EditDept','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (201,'p','tenant','CreateDept','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (202,'p','tenant','DeleteDept','DELETE','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (203,'p','tenant','QueryDeptList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (204,'p','tenant','QueryDeptMemberList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (205,'p','tenant','DeptMemberGrantRole','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (206,'p','tenant','RevokeDeptMemberRole','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (207,'p','tenant','EditDeptMember','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (208,'p','tenant','CreateDeptMember','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (209,'p','tenant','DeleteDeptMember','DELETE','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (223,'p','tenant','QueryUnboundUserList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (224,'p','admUser','QueryUserSystemMenuList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (225,'g','13','admUser','','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (229,'p','tenant','QueryUserButtons','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (238,'p','tenant','DeptMemberUnban','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (239,'p','admUser','QueryAllMenus','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (241,'p','tenant','DeptMemberBan','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (242,'p','tenant','QueryRoleTree','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (244,'p','tenant','QueryResourceMappingOptions','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (261,'p','tenant','QueryDictList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (262,'p','tenant','QueryDictValueList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (269,'p','tenant','QueryRoleList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (270,'p','tenant','QueryAllMenus','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (272,'p','tenant','QueryRecordList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (278,'g','superTenant','tenant','','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (279,'g','2','superTenant','','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (293,'p','superTenant','UpdateTenantAccountBalance','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (294,'p','superTenant','QueryTenantAccountList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (300,'p','superTenant','SseConnect','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (308,'p','tenant','QueryTenantPricing','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (311,'p','tenant','QuerySystemPricing','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (312,'p','tenant','UpdateTenantPricing','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (318,'p','tu','CreateAIDiagnoseTask','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (320,'p','tenant','TenantUserManage','(GET)|(POST)|(PUT)|(DELETE)|(PATCH)','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (321,'p','tu','QueryDictList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (322,'p','tu','QueryDictValueList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (323,'p','tu','QuerySystemFixedRoles','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (324,'p','tu','QuerySystemRoleOptions','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (325,'p','tu','QueryUserButtons','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (326,'p','tu','QueryUserSystemMenuList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (331,'p','tenant','QueryTenantUserAccount','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (332,'p','tenant','QueryTenantUserAccountRecord','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (333,'p','tenant','UserAccountRecharg','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (335,'p','tu','GetTenantUserAccountInfo','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (336,'p','tu','TenantUserWildcard','(GET)|(POST)|(PUT)|(DELETE)|(PATCH)','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (337,'p','tu','GeoTenantUserWildcard','(POST)|(PUT)|(DELETE)|(GET)|(PATCH)','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (338,'p','tenant','QueryRedemptionCodeList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (339,'p','tenant','AddRedemptionCode','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (340,'p','tenant','DelRedemptionCode','DELETE','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (341,'p','tu','QueryCloudFolderList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (342,'p','tu','GetCloudFolderTree','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (343,'p','tu','EditCloudFolder','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (344,'p','tu','AddCloudFolder','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (345,'p','tu','DelCloudFolder','DELETE','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (346,'p','tu','GetCloudFileCredential','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (347,'p','tu','QueryCloudFileList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (348,'p','tu','SaveCloudFile','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (349,'p','tu','DelCloudFile','DELETE','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (350,'p','tu','QueryCloudSpace','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (354,'p','superTenant','CreateSubmissionMedia','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (355,'p','superTenant','SubmissionMediaList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (356,'p','superTenant','GetSubmissionMedia','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (357,'p','superTenant','EditSubmissionMedia','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (358,'p','superTenant','DeleteSubmissionMedia','DELETE','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (359,'p','superTenant','CreateSubmissionOption','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (360,'p','superTenant','SubmissionOptionList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (361,'p','superTenant','SubmissionOptionAll','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (362,'p','superTenant','GetSubmissionOption','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (363,'p','superTenant','EditSubmissionOption','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (364,'p','superTenant','DeleteSubmissionOption','DELETE','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (365,'p','tenant','GetAccountInfo','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (366,'p','tenant','tenantGeoBusiness','(GET)|(PUT)|(POST)|(DELETE)|(PATCH)','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (367,'p','superTenant','ToggleSubmissionMediaStatus','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (368,'g','SubmissionMedia','admUser','','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (369,'p','SubmissionMedia','GeoTenantMemberPermission','(GET)|(POST)|(PUT)|(DELETE)|(PATCH)','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (373,'g','15','SubmissionMedia','','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (375,'p','admUser','QueryUserButtons','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (376,'p','admUser','QueryTenantUserDept','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (377,'p','tenant','QueryTenantUserDept','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (378,'p','tu','QueryTenantUserDept','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (379,'p','superTenant','QueryTenantUserDept','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (380,'p','tenant','CreateAccountPassword','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (381,'p','tenant','EditAccountPassword','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (382,'p','tenant','DeleteAccountPassword','DELETE','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (383,'p','tenant','GetAccountPassword','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (384,'p','tenant','AccountPasswordList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (385,'p','SubmissionMedia','AccountPasswordList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (386,'p','SubmissionMedia','GetAccountPassword','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (392,'p','superTenant','GetAccountInfo','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (393,'p','tenant','GeoTenantMemberPermission','(GET)|(POST)|(PUT)|(DELETE)|(PATCH)','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (394,'g','19','admUser','','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (395,'g','19','SubmissionMedia','','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (396,'p','superTenant','AddProvider','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (397,'p','superTenant','BatchQeuryProviderBalance','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (398,'p','superTenant','EditProvider','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (399,'p','superTenant','UpdateProviderStatus','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (400,'p','superTenant','DelProvider','DELETE','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (401,'p','superTenant','QeuryProviderList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (402,'p','superTenant','QeuryProviderDetail','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (403,'p','superTenant','AddModel','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (404,'p','superTenant','EditModel','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (405,'p','superTenant','UpdateModelStatus','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (406,'p','superTenant','DelModel','DELETE','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (407,'p','superTenant','QueryModelList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (408,'p','superTenant','QueryModelDetail','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (409,'p','superTenant','AddModelProvider','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (410,'p','superTenant','EditModelProvider','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (411,'p','superTenant','SwitchModelProviderStatus','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (412,'p','superTenant','DelModelProvider','DELETE','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (413,'p','superTenant','QueryModelProvider','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (414,'p','superTenant','AddModule','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (415,'p','superTenant','EditModule','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (416,'p','superTenant','UpdateModuleStatus','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (417,'p','superTenant','DelModule','DELETE','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (418,'p','superTenant','QueryModuleList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (419,'p','superTenant','QueryModuleDetail','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (420,'p','superTenant','AddModuleModel','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (421,'p','superTenant','EditModuleModel','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (422,'p','superTenant','DelModuleModel','DELETE','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (423,'p','superTenant','QeuryModuleModelList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (424,'p','superTenant','AddTenant','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (425,'p','superTenant','EditTenant','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (426,'p','superTenant','DelTenant','DELETE','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (427,'p','superTenant','UpdateTenantStatus','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (428,'p','superTenant','QueryTenantDetail','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (429,'p','superTenant','QueryTenantList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (430,'p','superTenant','AddTenantModelPrice','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (431,'p','superTenant','EditTenantModelPrice','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (432,'p','superTenant','DelTenantModelPrice','DELETE','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (433,'p','superTenant','QueryTenantModelPrice','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (434,'p','superTenant','QueryTenantModelPriceDetail','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (435,'p','tenant','AicreationTenantSet','(POST)|(PUT)|(DELETE)|(PATCH)|(GET)','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (436,'p','superTenant','GetTenantList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (437,'p','tu','AicreationTenantUserSet','(GET)|(PUT)|(POST)|(DELETE)|(PATCH)','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (438,'p','tu','AISitebuilderWildcard','(POST)|(PUT)|(DELETE)|(GET)|(PATCH)','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (439,'p','tu','AIDiagnoseTaskGroup','(GET)|(POST)|(PUT)|(PATCH)|(DELETE)','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (440,'p','tenant','AIDiagnoseTaskGroup','(GET)|(POST)|(PUT)|(PATCH)|(DELETE)','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (441,'p','tu','QueryPricingInfo','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (442,'p','tenant','QueryPricingInfo','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (443,'p','tenant','CustomerNotificationUnread','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (444,'p','tenant','CustomerNotificationList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (445,'p','tenant','CustomerNotificationDetail','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (446,'p','tu','QuerySiteAnalyticsOverview','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (447,'p','tu','QuerySiteAnalyticsTrend','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (448,'p','tu','QuerySiteAnalyticsBreakdown','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (449,'p','tu','QuerySiteAnalyticsQuality','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (450,'p','tenant','QueryUserDashboardContext','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (451,'p','tenant','QueryUserDashboardOverview','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (452,'p','tenant','QueryGeoDashboardOverview','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (453,'p','tenant','QueryAicreationDashboardOverview','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (454,'p','tenant','QuerySitebuilderDashboardOverview','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (455,'p','tu','QueryUserDashboardContext','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (456,'p','tu','QueryUserDashboardOverview','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (457,'p','tu','QueryGeoDashboardOverview','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (458,'p','tu','QueryAicreationDashboardOverview','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (459,'p','tu','QuerySitebuilderDashboardOverview','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (460,'p','admUser','QueryUserDashboardContext','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (461,'p','tenant','QueryCustomerNotificationBanner','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (462,'p','tu','QueryCustomerNotificationBanner','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (463,'p','tu','QuerySiteAnalyticsEvents','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (464,'p','tenant','UpdateGeoAiDiagnoseTaskAdminCancel','PUT','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (467,'p','tenant','CreateSeoDiagnoseTaskCreate','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (468,'p','tenant','QuerySeoDiagnoseTaskList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (469,'p','tenant','QuerySeoDiagnoseTaskDetail','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (470,'p','tenant','QueryGeoSeoDiagnoseOptions','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (471,'p','tu','CreateSeoDiagnoseTaskCreate','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (472,'p','tu','QuerySeoDiagnoseTaskList','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (473,'p','tu','QuerySeoDiagnoseTaskDetail','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (474,'p','tu','QueryGeoSeoDiagnoseOptions','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (475,'p','tenant','CreateGeoSpecialDiagnosisTasks','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (476,'p','tenant','QueryGeoSpecialDiagnosisTasks','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (477,'p','tenant','QuerySpecialDiagnosisTasksWords','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (478,'p','tenant','QueryGeoSpecialDiagnosisKeywords','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (479,'p','tenant','QueryGeoSpecialDiagnosisPricing','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (480,'p','tenant','QueryGeoSpecialDiagnosisTasksByID','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (481,'p','tu','CreateGeoSpecialDiagnosisTasks','POST','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (482,'p','tu','QueryGeoSpecialDiagnosisTasks','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (483,'p','tu','QuerySpecialDiagnosisTasksWords','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (484,'p','tu','QueryGeoSpecialDiagnosisKeywords','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (485,'p','tu','QueryGeoSpecialDiagnosisPricing','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (486,'p','tu','QueryGeoSpecialDiagnosisTasksByID','GET','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (487,'p','tenant','GeoMaterialGroup','(GET)|(POST)|(PUT)|(PATCH)|(DELETE)','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (488,'p','tenant','UserMaterialCloudGroup','(GET)|(POST)|(PUT)|(DELETE)','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (489,'p','tenant','GeoArticleCreationGroup','(GET)|(POST)|(PUT)|(DELETE)','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (490,'p','tenant','GeoMediaReleaseGroup','(GET)|(POST)|(PUT)|(DELETE)','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (491,'p','tu','GeoMaterialGroup','(GET)|(POST)|(PUT)|(PATCH)|(DELETE)','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (492,'p','tu','UserMaterialCloudGroup','(GET)|(POST)|(PUT)|(DELETE)','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (493,'p','tu','GeoArticleCreationGroup','(GET)|(POST)|(PUT)|(DELETE)','','','');
INSERT INTO `sourcebuild-geo-api-rules` VALUES (494,'p','tu','GeoMediaReleaseGroup','(GET)|(POST)|(PUT)|(DELETE)','','','');
/*!40000 ALTER TABLE `sourcebuild-geo-api-rules` ENABLE KEYS */;
UNLOCK TABLES;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

