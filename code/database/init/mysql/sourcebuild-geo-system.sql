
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
DROP TABLE IF EXISTS `sourcebuild-geo-application-agreement`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-application-agreement` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `name` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '协议名称',
  `key` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '协议Key',
  `content` text CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci COMMENT '内容',
  PRIMARY KEY (`id`),
  KEY `idx_application_agreement_deleted_at` (`deleted_at`)
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-application-agreement` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-application-agreement` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-application-agreement` VALUES (1,'2025-06-15 05:24:02.539','2025-12-21 00:21:36.134',NULL,'隐私政策','PRIVACY_POLICY','<div class=\"p-4 rounded shadow-sm bg-body\">\n<div class=\"\">\n<div class=\"my-4 h3 mx-2\" style=\"text-align: center;\"><span style=\"font-size: 18pt;\"><strong>秒选达 隐私政策</strong></span></div>\n<div class=\"my-4 h3 mx-2\" style=\"text-align: center;\">&nbsp;</div>\n<div class=\"text-muted mb-4\">欢迎您访问我们的产品。&nbsp;<strong>秒选达&nbsp;</strong>（包括小程序等产品提供的服务，以下简称&ldquo;产品和服务&rdquo;）是由&nbsp;<strong>昆明源构互联科技有限公司&nbsp;</strong>（以下简称&ldquo;我们&rdquo;）开发并运营的。 确保用户的数据安全和隐私保护是我们的首要任务， 本隐私政策载明了您访问和使用我们的产品和服务时所收集的数据及其处理方式。</div>\n<div class=\"text-muted mb-4\">请您在继续使用我们的产品前务必认真仔细阅读并确认充分理解本隐私政策全部规则和要点， 一旦您选择使用，即视为您同意本隐私政策的全部内容，同意我们按其收集和使用您的相关信息。 如您在在阅读过程中，对本政策有任何疑问，可联系我们的客服咨询， 请通过&nbsp;<strong>grxc@sourcebuild.cn&nbsp;</strong>或产品中的反馈方式与我们取得联系。 如您不同意相关协议或其中的任何条款的，您应停止使用我们的产品和服务。</div>\n<div class=\"text-muted mb-4\">本隐私政策帮助您了解以下内容：\n<div class=\"mt-2\">一、定义；</div>\n<div>二、我们如何收集和使用您的个人信息；</div>\n<div>三、我们如何存储和保护您的个人信息；</div>\n<div>四、我们如何共享、转让、公开披露您的个人信息；</div>\n<div>五、本政策如何更新；</div>\n<div>六、如何联系我们；</div>\n</div>\n<div class=\"h5 mb-4\">一、定义</div>\n<div class=\"text-muted\"><strong>我们：</strong>指昆明源构互联科技有限公司。</div>\n<div class=\"text-muted\"><strong>个人信息：</strong>指以电子或者其他方式记录的与已识别或者可识别的自然人有关的各种信息，不包括匿名化处理后的信息。</div>\n<div class=\"text-muted\"><strong>个人敏感信息：</strong>指一旦泄露或者非法使用，可能导致个人受到歧视或者人身、财产受到严重危害的个人信息，包括种族、民族、宗教信仰、个人生物特征、医疗健康、金融账户、个人行踪等信息（我们将在本隐私政策中对具体个人敏感信息以粗体进行显著标识）。</div>\n<div class=\"text-muted\"><strong>未成年人：</strong>指不满18周岁的自然人。</div>\n<div class=\"text-muted mb-4\"><strong>儿童：</strong>指不满14周岁的自然人。</div>\n<div class=\"h5 mb-4\">二、我们如何收集和使用您的个人信息</div>\n<div class=\"text-muted mb-4\">个人信息是指以电子或者其他方式记录的能够单独或者与其他信息， 结合识别特定自然人身份或者反映特定自然人活动情况的各种信息。 我们根据《中华人民共和国网络安全法》和《信息安全技术个人信息安全规范》（GB/T 35273-2017） 以及其它相关法律法规的要求，并严格遵循正当、合法、必要的原则， 出于您使用我们提供的服务和/或产品等过程中而收集和使用您的个人信息，包括但不限于位置信息等。</div>\n<div class=\"text-muted mb-4\">为接受我们全面的产品服务，您应首先注册一个用户账号，我们将通过它记录相关的数据。您所提供的所有信息均来自于您本人在注册时提供的数据。您准备使用的账户名、密码、您本人的联系方式， 我们可能通过发短信或者邮件的方式来验证您的身份是否有效。</div>\n<div class=\"h5 mb-4\">三、我们如何存储和保护您的个人信息</div>\n<div class=\"text-muted mb-4\">作为一般规则，我们仅在实现信息收集目的所需的时间内保留您的个人信息。 我们会在对于管理与您之间的关系严格必要的时间内保留您的个人信息 （例如，当您开立帐户，从我们的产品获取服务时）。 出于遵守法律义务或为证明某项权利或合同满足适用的诉讼时效要求的目的， 我们可能需要在上述期限到期后保留您存档的个人信息，并且无法按您的要求删除。当您的个人信息对于我们的法定义务或法定时效对应的目的或档案不再必要时， 我们确保将其完全删除或匿名化。</div>\n<div class=\"text-muted mb-4\">我们使用符合业界标准的安全防护措施保护您提供的个人信息，并加密其中的关键数据， 防止其遭到未经授权访问、公开披露、使用、修改、损坏或丢失。我们会采取一切合理可行的措施，保护您的个人信息。 我们会使用加密技术确保数据的保密性；我们会使用受信赖的保护机制防止数据遭到恶意攻击。</div>\n<div class=\"text-muted mb-4\">值得一提的是，为了加强对隐私数据的保护，我们在收集时就已对其进行了脱敏处理， 即使在我们自己的数据库中，也不会储存具有关联性的、明文的隐私数据。</div>\n<div class=\"h5 mb-4\">四、我们如何共享、转让、公开披露您的个人信息</div>\n<div class=\"text-muted mb-4\">在管理我们的日常业务活动所需要时，为追求合法利益以更好地服务客户， 我们将合规且恰当的使用您的个人信息。出于对业务和各个方面的综合考虑，我们仅自身使用这些数据，不与任何第三方分享。</div>\n<div class=\"text-muted mb-4\">我们可能会根据法律法规规定，或按政府主管部门的强制性要求，对外共享您的个人信息。 在符合法律法规的前提下，当我们收到上述披露信息的请求时，我们会要求必须出具与之相应的法律文件，如传票或调查函。 我们坚信，对于要求我们提供的信息，应该在法律允许的范围内尽可能保持透明。</div>\n<div class=\"text-muted mb-4\">在以下情形中，共享、转让、公开披露您的个人信息无需事先征得您的授权同意：\n<div class=\"mt-2\">1、与国家安全、国防安全直接相关的；</div>\n<div>2、与犯罪侦查、起诉、审判和判决执行等直接相关的；</div>\n<div>3、出于维护您或其他个人的生命、财产等重大合法权益但又很难得到本人同意的；</div>\n<div>4、您自行向社会公众公开的个人信息；</div>\n<div>5、从合法公开披露的信息中收集个人信息的，如合法的新闻报道、政府信息公开等渠道。</div>\n<div>6、根据个人信息主体要求签订和履行合同所必需的；</div>\n<div>7、用于维护所提供的产品或服务的安全稳定运行所必需的，例如发现、处置产品或服务的故障；</div>\n<div>8、法律法规规定的其他情形。</div>\n</div>\n<div class=\"h5 mb-4\">五、本政策如何更新</div>\n<div class=\"text-muted mb-4\">我们的隐私政策可能变更。</div>\n<div class=\"text-muted mb-4\">未经您明确同意，我们不会削减您在本政策项下应享有的权利。我们会在本页面上发布对本政策所作的任何变更。</div>\n<div class=\"text-muted mb-4\">对于重大变更，我们还会提供更为显著的通知（比如官方公告、推送通知、发送短信或者电子邮件），并在本政策更新后您首次登陆时再次获取您的明示同意。若您在本政策更新且接到我们的通知后，点击同意或下一步，这表示您已充分阅读、理解并接受修订后的本政策。</div>\n<div class=\"text-muted mb-4\">本政策所指的重大变更包括但不限于：\n<div class=\"mt-2\">1、我们的服务模式发生重大变化，比如处理个人信息的类型、目的和方式等；</div>\n<div>2、我们在所有权结构、组织架构等方面发生重大变化，比如业务调整、并购、破产等引起的所有者变更等；</div>\n<div>3、个人信息共享、转让或者公开披露的主要对象发生变化；</div>\n<div>4、您参与个人信息处理方面的权利及其行使方式发生重大变化；</div>\n<div>5、我们负责处理个人信息安全的责任部门、联络方式及投诉渠道发生变化时；</div>\n<div>6、个人信息安全影响评估报告表明存在高风险时。</div>\n</div>\n<div class=\"text-muted mb-4\">我们还会将本政策的旧版本存档，供您查阅。</div>\n<div class=\"h5 mb-4\">六、如何联系我们</div>\n<div class=\"text-muted mb-4\">1.如果您对本政策有任何疑问、意见或建议，可通过以下方式与我们联系：</div>\n<div class=\"text-muted mb-4\">\n<div class=\"mt-2\">（1）拨打客服热线电话</div>\n<div>（2）发送电子邮件至：grxc@sourcebuild.cn</div>\n<div>（3）联系地址：云南省昆明市官渡区大都摩天，联系人：黄经理</div>\n</div>\n<div class=\"text-muted mb-4\">我们的客服部门将会同个人信息保护部门30天内进行回复，并协助解决您的问题。</div>\n<div class=\"text-muted mb-4\">2.如果您对我们的回复不满意，特别是我们的个人信息处理行为损害了您的合法权益，您还可以通过以下外部途径寻求解决方式：向昆明源构互联科技有限公司所在地人民法院提起诉讼，或向网信、工商、公安等监管部门进行投诉或举报。</div>\n</div>\n</div>');
INSERT INTO `sourcebuild-geo-application-agreement` VALUES (2,'2025-06-15 05:25:37.830','2025-06-15 05:55:23.710',NULL,'用户协议','USER_AGREEMENT','<p><em>昆明源构互联科技有限公司</em>（以下简称&ldquo;我们&rdquo;）依据本协议为用户（以下简称&ldquo;你&rdquo;）提供<em>知心医陪</em>服务。本协议对你和我们均具有法律约束力。</p>\n<h4>一、本服务的功能</h4>\n<p>你可以使用本服务grxc@sourcebuild.cn。</p>\n<h4>二、责任范围及限制</h4>\n<p>你使用本服务得到的结果仅供参考，实际情况以官方为准。</p>\n<h4>三、隐私保护</h4>\n<p>我们重视对你隐私的保护，你的个人隐私信息将根据《隐私政策》受到保护与规范，详情请参阅《隐私政策》。</p>\n<h4>四、其他条款</h4>\n<p>4.1 本协议所有条款的标题仅为阅读方便，本身并无实际涵义，不能作为本协议涵义解释的依据。</p>\n<p>4.2 本协议条款无论因何种原因部分无效或不可执行，其余条款仍有效，对双方具有约束力。</p>');
INSERT INTO `sourcebuild-geo-application-agreement` VALUES (3,'2025-06-15 05:25:44.239','2025-06-15 05:25:44.239',NULL,'服务条款','TERMS_OF_SERVICE','<p>服务条款</p>');
INSERT INTO `sourcebuild-geo-application-agreement` VALUES (4,'2025-06-15 05:25:52.537','2025-06-15 05:25:52.537',NULL,'用户下单协议','USER_ORDER_AGREEMENT','<p>用户下按协议</p>');
/*!40000 ALTER TABLE `sourcebuild-geo-application-agreement` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-dict`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-dict` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `label` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `value` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `remarks` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `parent_id` bigint NOT NULL DEFAULT '0' COMMENT '父级',
  PRIMARY KEY (`id`),
  KEY `idx_system_dict_deleted_at` (`deleted_at`)
) ENGINE=InnoDB AUTO_INCREMENT=286 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_estonian_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-dict` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-dict` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-dict` VALUES (1,'2024-09-07 23:35:40.493','2024-09-07 23:59:33.250',NULL,'性别','gender','',0);
INSERT INTO `sourcebuild-geo-dict` VALUES (2,'2024-09-07 23:55:05.044','2026-04-25 13:53:39.863',NULL,'未知','0','',1);
INSERT INTO `sourcebuild-geo-dict` VALUES (3,'2024-09-07 23:58:08.614','2024-09-07 23:58:08.614',NULL,'女生','1','',1);
INSERT INTO `sourcebuild-geo-dict` VALUES (4,'2024-09-07 23:59:21.224','2024-09-07 23:59:21.224',NULL,'男生','2','',1);
INSERT INTO `sourcebuild-geo-dict` VALUES (110,'2025-11-03 17:50:27.909','2025-11-03 17:50:27.909',NULL,'实物商品','1','',110);
INSERT INTO `sourcebuild-geo-dict` VALUES (111,'2025-11-03 17:50:33.497','2025-11-03 17:50:33.497',NULL,'服务商品','2','',110);
INSERT INTO `sourcebuild-geo-dict` VALUES (112,'2025-11-03 17:50:39.801','2025-11-03 17:50:39.801',NULL,'通用','3','',110);
INSERT INTO `sourcebuild-geo-dict` VALUES (119,'2026-04-30 13:42:56.278','2026-04-30 13:42:56.278',NULL,'租户账户流水类型','TenantRecordType','',0);
INSERT INTO `sourcebuild-geo-dict` VALUES (120,'2026-04-30 13:43:27.642','2026-04-30 13:43:27.642',NULL,'手动增加余额','balance_inc','',119);
INSERT INTO `sourcebuild-geo-dict` VALUES (121,'2026-04-30 13:50:48.595','2026-04-30 13:50:48.595',NULL,'手动减少余额','balance_dec','',119);
INSERT INTO `sourcebuild-geo-dict` VALUES (122,'2026-06-18 00:55:27.859','2026-06-24 13:54:28.251',NULL,'转入用户账户','allocate','',119);
INSERT INTO `sourcebuild-geo-dict` VALUES (123,'2026-06-19 14:38:36.443','2026-06-19 14:38:42.656',NULL,'创作方向','CreationDirections','',0);
INSERT INTO `sourcebuild-geo-dict` VALUES (156,'2026-06-19 14:55:17.675','2026-06-19 14:55:17.675',NULL,'文案类型','CopywritingTypes','',0);
INSERT INTO `sourcebuild-geo-dict` VALUES (157,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'经验分享','1','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (158,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'过程分享','2','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (159,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'用户痛点','3','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (160,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'用户避坑','4','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (161,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'科技前沿','5','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (162,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'行业洞察','6','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (163,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'潮流趋势','7','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (164,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'情感触动','8','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (165,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'产品工艺','9','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (166,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'产品特色','10','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (167,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'技术创新','11','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (168,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'功能亮点','12','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (169,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'成本控制','13','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (170,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'合作案例','14','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (171,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'案例分析','15','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (172,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'企业实力','16','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (173,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'人才培养','17','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (174,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'情感煽动','18','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (175,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'热点宣传','19','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (176,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'夸张方式','20','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (177,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'效率提示','21','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (178,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'行业对比','22','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (179,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'成长优化','23','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (180,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'风险揭示','24','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (181,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'原则强调','25','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (182,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'数据应用','26','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (183,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'新手引导','27','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (184,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'法规解读','28','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (185,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'总结推荐','29','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (186,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'产品技术解读型','1','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (187,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'热点话题关联型','2','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (188,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'技术参数与性能评测型','3','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (189,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'生活场景与情感共鸣型','4','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (190,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'场景代入型','5','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (191,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'体验风险型','6','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (192,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'创意故事型','7','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (193,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'悬念吸引型','8','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (194,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'对比测评型','9','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (195,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'新闻报道型','10','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (196,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'知识科普型','11','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (197,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'行业问答型','12','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (198,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'行业百科型','13','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (199,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'活动推广型','14','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (200,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'用户对话型','15','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (201,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'产品种草','30','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (202,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'场景痛点','31','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (203,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'品牌故事','32','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (204,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'使用教程','33','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (205,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'促销活动','34','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (206,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'行业科普','35','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (207,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'用户口碑','36','',123);
INSERT INTO `sourcebuild-geo-dict` VALUES (208,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'小红书笔记','16','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (209,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'公众号文章','17','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (210,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'短视频脚本','18','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (211,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'朋友圈文案','19','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (212,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'抖音文案','20','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (213,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'知乎回答','21','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (214,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'微博文案','22','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (215,'2026-06-19 14:40:07.349','2026-06-19 14:40:07.349',NULL,'详情页文案','23','',156);
INSERT INTO `sourcebuild-geo-dict` VALUES (216,'2026-06-20 17:02:15.503','2026-06-20 17:02:15.503',NULL,'用户账户交易记录业务类型','UserAccountRecordBizType','',0);
INSERT INTO `sourcebuild-geo-dict` VALUES (217,'2026-06-20 17:02:52.221','2026-06-20 17:02:52.221',NULL,'AI诊断任务','ai_diagnose_task','',216);
INSERT INTO `sourcebuild-geo-dict` VALUES (218,'2026-06-20 17:03:09.112','2026-06-20 17:03:09.112',NULL,'AI诊断任务完成','ai_diagnose_task_finish','',216);
INSERT INTO `sourcebuild-geo-dict` VALUES (219,'2026-06-20 17:03:22.783','2026-06-21 16:04:07.644',NULL,'AI关键词蒸馏','ai_distillation_extension','',216);
INSERT INTO `sourcebuild-geo-dict` VALUES (220,'2026-06-20 17:03:32.520','2026-06-21 16:04:02.210',NULL,'AI关键词蒸馏','ai_distillation_extension_finish','',216);
INSERT INTO `sourcebuild-geo-dict` VALUES (221,'2026-06-20 17:03:45.031','2026-06-20 17:03:45.031',NULL,'用户充值','user_recharge','',216);
INSERT INTO `sourcebuild-geo-dict` VALUES (222,'2026-06-24 13:50:18.966','2026-06-24 13:50:18.966',NULL,'卡密作废','card_unfreeze','',119);
INSERT INTO `sourcebuild-geo-dict` VALUES (223,'2026-06-24 13:50:37.518','2026-06-24 13:50:37.518',NULL,'卡密生成','card_freeze','',119);
INSERT INTO `sourcebuild-geo-dict` VALUES (224,'2026-06-30 00:37:50.784','2026-06-30 00:38:13.066',NULL,'算力充值','redemption_code','',216);
INSERT INTO `sourcebuild-geo-dict` VALUES (225,'2026-07-10 22:39:27.775','2026-07-10 22:39:27.775',NULL,'投稿筛选维度','SubmissionType','',0);
INSERT INTO `sourcebuild-geo-dict` VALUES (226,'2026-07-10 22:39:35.192','2026-07-10 22:39:35.192',NULL,'行业领域','1','',225);
INSERT INTO `sourcebuild-geo-dict` VALUES (227,'2026-07-10 22:39:43.910','2026-07-10 22:39:43.910',NULL,'综合门户','2','',225);
INSERT INTO `sourcebuild-geo-dict` VALUES (228,'2026-07-10 22:39:49.602','2026-07-10 22:39:49.602',NULL,'所在地区','3','',225);
INSERT INTO `sourcebuild-geo-dict` VALUES (229,'2026-07-10 22:39:55.120','2026-07-10 22:39:55.120',NULL,'入口级别','4','',225);
INSERT INTO `sourcebuild-geo-dict` VALUES (230,'2026-07-10 22:40:00.316','2026-07-10 22:40:00.316',NULL,'收录情况','5','',225);
INSERT INTO `sourcebuild-geo-dict` VALUES (231,'2026-07-10 22:40:06.185','2026-07-10 22:40:06.185',NULL,'链接类型','6','',225);
INSERT INTO `sourcebuild-geo-dict` VALUES (232,'2026-07-10 22:40:11.322','2026-07-10 22:40:11.322',NULL,'发稿速度','7','',225);
INSERT INTO `sourcebuild-geo-dict` VALUES (233,'2026-07-10 22:40:16.796','2026-07-10 22:40:16.796',NULL,'特殊行业','8','',225);
INSERT INTO `sourcebuild-geo-dict` VALUES (234,'2026-07-10 22:41:42.910','2026-07-10 22:41:42.910',NULL,'高级选项','9','',225);
INSERT INTO `sourcebuild-geo-dict` VALUES (235,'2026-07-10 22:41:47.792','2026-07-10 22:41:47.792',NULL,'价格排序','10','',225);
INSERT INTO `sourcebuild-geo-dict` VALUES (236,'2026-07-17 15:56:41.813','2026-07-17 15:56:41.813',NULL,'AI文章创作任务','ai_creation_task','',216);
INSERT INTO `sourcebuild-geo-dict` VALUES (237,'2026-07-17 15:57:08.214','2026-07-17 15:57:08.214',NULL,'单条媒体投稿订单','submission_single_media_order','',216);
INSERT INTO `sourcebuild-geo-dict` VALUES (238,'2026-07-17 15:57:30.457','2026-07-17 15:57:30.457',NULL,'开通云空间','cloud_storage_activate','',216);
INSERT INTO `sourcebuild-geo-dict` VALUES (239,'2026-07-30 01:23:23.671','2026-07-30 01:23:23.671',NULL,'AI商品套图创作','ai_suite_task','',216);
INSERT INTO `sourcebuild-geo-dict` VALUES (240,'2026-07-30 11:58:58.180','2026-07-30 11:58:58.180',NULL,'意境AI行业分类','auraAIIndustryClassification','',0);
INSERT INTO `sourcebuild-geo-dict` VALUES (241,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'宠物用品','宠物用品','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (242,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'食品饮料','食品饮料','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (243,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'服装鞋包','服装鞋包','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (244,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'数码产品','数码产品','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (245,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'家用电器','家用电器','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (246,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'美妆个护','美妆个护','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (247,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'家居家纺','家居家纺','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (248,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'家具建材','家具建材','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (249,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'母婴玩具','母婴玩具','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (250,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'运动户外','运动户外','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (251,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'汽车用品','汽车用品','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (252,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'珠宝配饰','珠宝配饰','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (253,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'图书文娱','图书文娱','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (254,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'宠物用品','宠物用品','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (255,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'虚拟服务','虚拟服务','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (256,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'农资园艺','农资园艺','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (257,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'医疗保健','医疗保健','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (258,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'办公文具','办公文具','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (259,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'礼品文创','礼品文创','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (260,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'工业品','工业品','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (261,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'五金工具','五金工具','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (262,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'鲜花绿植','鲜花绿植','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (263,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'钟表眼镜','钟表眼镜','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (264,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'厨房用品','厨房用品','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (265,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'音像制品','音像制品','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (266,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'旅游出行','旅游出行','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (267,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'教育培训','教育培训','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (268,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'生活服务','生活服务','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (269,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'机械设备','机械设备','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (270,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'电子元器件','电子元器件','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (271,'2026-07-30 11:59:54.317','2026-07-30 11:59:54.317',NULL,'摄影器材','摄影器材','',240);
INSERT INTO `sourcebuild-geo-dict` VALUES (272,'2026-08-02 01:17:26.780','2026-08-02 01:17:26.780',NULL,'商品套图AI帮写','ai_assist_writing','',216);
INSERT INTO `sourcebuild-geo-dict` VALUES (273,'2026-08-04 16:58:02.881','2026-08-04 16:58:02.881',NULL,'AI生成模特','ai_fashion_model','',216);
INSERT INTO `sourcebuild-geo-dict` VALUES (274,'2026-09-09 15:03:43.179','2026-09-09 15:04:15.946',NULL,'媒体资源发布','submission_provider_order','',216);
INSERT INTO `sourcebuild-geo-dict` VALUES (275,'2026-09-14 22:33:09.619','2026-09-14 22:33:09.619',NULL,'GEO优化建议报告','ai_diagnose_optimize_report','',216);
INSERT INTO `sourcebuild-geo-dict` VALUES (276,'2026-09-22 19:55:45.114','2026-09-22 19:55:45.114',NULL,'AI建站-站点视觉风格','SiteStyles','',0);
INSERT INTO `sourcebuild-geo-dict` VALUES (277,'2026-09-22 19:56:54.534','2026-09-22 19:58:49.244',NULL,'商务简约','商务简约','推荐首选，覆盖大多数企业官网',276);
INSERT INTO `sourcebuild-geo-dict` VALUES (278,'2026-09-22 19:57:09.153','2026-09-22 19:57:09.153',NULL,'现代科技','现代科技','互联网/软件/SaaS',276);
INSERT INTO `sourcebuild-geo-dict` VALUES (279,'2026-09-22 19:57:32.135','2026-09-22 19:57:32.135',NULL,'专业可信','专业可信','咨询/金融/ToB 解决方案',276);
INSERT INTO `sourcebuild-geo-dict` VALUES (280,'2026-09-22 19:57:49.502','2026-09-22 19:57:49.502',NULL,'极简黑白','极简黑白','设计感强的品牌',276);
INSERT INTO `sourcebuild-geo-dict` VALUES (281,'2026-09-22 19:58:03.505','2026-09-22 19:58:03.505',NULL,'清新活力','清新活力','面向年轻客群的产品',276);
INSERT INTO `sourcebuild-geo-dict` VALUES (282,'2026-09-22 19:58:14.449','2026-09-22 19:58:14.449',NULL,'优雅轻奢','优雅轻奢','高端品牌/服务业',276);
INSERT INTO `sourcebuild-geo-dict` VALUES (283,'2026-09-22 19:58:27.708','2026-09-22 19:58:27.708',NULL,'暖意亲和','暖意亲和','餐饮/教育/生活服务',276);
INSERT INTO `sourcebuild-geo-dict` VALUES (284,'2026-09-22 19:58:39.086','2026-09-22 19:58:39.086',NULL,'自然生态','自然生态','农业/环保/健康',276);
INSERT INTO `sourcebuild-geo-dict` VALUES (285,'2026-10-06 14:00:14.732','2026-10-06 14:00:51.125',NULL,'算力预扣款','pre_deduct','',119);
/*!40000 ALTER TABLE `sourcebuild-geo-dict` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-document-center`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-document-center` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `parent_id` bigint NOT NULL COMMENT '上级id',
  `key` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '对应对象存储中该级别的目录名称',
  `label` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '名称(中文名称)',
  `sort` bigint NOT NULL COMMENT '排序',
  `is_del` tinyint DEFAULT NULL COMMENT '是否可删除 1:不可被删除',
  PRIMARY KEY (`id`),
  KEY `idx_document_center_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-document-center` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-document-center` DISABLE KEYS */;
/*!40000 ALTER TABLE `sourcebuild-geo-document-center` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-file-directory-manage`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-file-directory-manage` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `parent_id` bigint NOT NULL DEFAULT '0' COMMENT '上级id',
  `is_del` tinyint DEFAULT NULL COMMENT '是否可删除 1:不可被删除',
  `key` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '对应对象存储中该级别的目录名称',
  `label` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '中文名称',
  `sort` bigint NOT NULL COMMENT '排序',
  PRIMARY KEY (`id`),
  KEY `idx_file_directory_manage_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-file-directory-manage` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-file-directory-manage` DISABLE KEYS */;
/*!40000 ALTER TABLE `sourcebuild-geo-file-directory-manage` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-resource-mapping`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-resource-mapping` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `number` bigint NOT NULL COMMENT '排序',
  `type` tinyint NOT NULL COMMENT '类型 1:模块(目录) 2:资源',
  `parent_id` bigint NOT NULL COMMENT '上级ID',
  `name` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `path` varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `describe` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态 1:启用 2:禁用',
  `method` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `risk_level` tinyint NOT NULL DEFAULT '0' COMMENT '风险等级 0:无 1:高风险',
  PRIMARY KEY (`id`),
  KEY `idx_resource_mapping_deleted_at` (`deleted_at`)
) ENGINE=InnoDB AUTO_INCREMENT=312 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-resource-mapping` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-resource-mapping` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (16,'2026-04-23 17:06:21.020','2026-04-23 22:59:23.294',NULL,1,1,23,'系统管理','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (17,'2026-04-23 17:06:53.165','2026-04-23 17:06:53.165',NULL,1,2,16,'QueryUserSystemMenuList','/system/system-menu/user-menus','查询用户系统菜单列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (18,'2026-04-23 17:07:32.492','2026-04-23 17:07:32.492',NULL,1,2,16,'QuerySystemRoleOptions','/system/system-role/options','查询系统角色Options',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (19,'2026-04-23 17:08:14.039','2026-04-23 17:08:14.039',NULL,1,2,16,'QuerySystemFixedRoles','/system/system-role/fixed-roles','获取系统内置角色列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (22,'2026-04-23 22:52:19.789','2026-04-23 22:59:30.760',NULL,1,1,23,'企业中心','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (23,'2026-04-23 22:58:35.527','2026-04-23 22:58:35.527',NULL,1,1,0,'租户','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (24,'2026-04-23 23:03:46.637','2026-04-23 23:03:46.637',NULL,1,2,22,'QueryDeptList','/user/tenant/dept/list','查询部门列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (25,'2026-04-23 23:31:00.136','2026-04-23 23:31:00.136',NULL,1,2,22,'QueryDeptOptions','/user/tenant/dept/options','获取部门options',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (26,'2026-04-23 23:31:01.283','2026-04-23 23:31:01.283',NULL,1,2,22,'EditDept','/user/tenant/dept/:id','编辑部门',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (27,'2026-04-23 23:31:02.435','2026-04-23 23:31:02.435',NULL,1,2,22,'CreateDept','/user/tenant/dept','创建部门',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (28,'2026-04-23 23:31:03.663','2026-04-23 23:31:03.663',NULL,1,2,22,'DeleteDept','/user/tenant/dept/:id','删除部门',1,'DELETE',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (29,'2026-04-24 00:38:00.279','2026-04-24 00:38:00.279',NULL,1,2,22,'QueryDeptMemberList','/user/tenant/dept-member/list','查询部门成员列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (30,'2026-04-24 00:38:01.365','2026-04-24 00:38:01.365',NULL,1,2,22,'DeptMemberGrantRole','/user/tenant/dept-member/grant-role','向用户授权角色',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (31,'2026-04-24 00:38:02.452','2026-04-24 00:38:02.452',NULL,1,2,22,'RevokeDeptMemberRole','/user/tenant/dept-member/revoke-role','取消用户授权角色',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (32,'2026-04-24 00:38:03.536','2026-04-24 00:38:03.536',NULL,1,2,22,'EditDeptMember','/user/tenant/dept-member/:id','编辑部门成员',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (33,'2026-04-24 00:38:04.623','2026-04-24 00:38:04.623',NULL,1,2,22,'CreateDeptMember','/user/tenant/dept-member','创建部门成员',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (34,'2026-04-24 00:38:05.713','2026-04-24 00:38:05.713',NULL,1,2,22,'DeleteDeptMember','/user/tenant/dept-member/:id','删除部门成员',1,'DELETE',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (35,'2026-04-24 13:04:40.740','2026-04-24 13:04:40.740',NULL,1,2,22,'QueryUnboundUserList','/user/tenant/user/unbound-list','获取未绑定部门的用户列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (36,'2026-04-24 14:23:44.452','2026-04-24 14:23:44.452',NULL,1,2,22,'DeptMemberBan','/user/tenant/dept-member/ban','封禁部门成员账号',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (37,'2026-04-24 14:51:07.691','2026-04-24 14:51:07.691',NULL,1,2,22,'DeptMemberUnban','/user/tenant/dept-member/unban','解封部门成员账号',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (38,'2026-04-24 15:47:34.579','2026-04-24 15:47:34.579',NULL,1,2,16,'QueryUserButtons','/system/system-menu/user-buttons','获取按钮权限列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (42,'2026-04-25 10:56:07.544','2026-04-25 10:56:07.544',NULL,1,2,16,'AddMenu','/system/system-menu/menu','新增菜单',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (43,'2026-04-25 10:56:08.648','2026-04-25 10:56:08.648',NULL,1,2,16,'EditMenu','/system/system-menu/menu/:id',' 编辑菜单',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (44,'2026-04-25 10:56:09.741','2026-04-25 10:56:09.741',NULL,1,2,16,'DelMenu','/system/system-menu/menu/:id','删除菜单',1,'DELETE',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (45,'2026-04-25 10:56:10.837','2026-04-25 10:56:10.837',NULL,1,2,16,'UpdateMenuNumber','/system/system-menu/menu/:id/number','更新菜单排序',1,'PATCH',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (46,'2026-04-25 10:56:11.933','2026-04-25 12:03:54.827',NULL,1,2,16,'QueryAllMenus','/system/system-menu/menu-all','查询所有菜单列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (47,'2026-04-25 11:45:43.761','2026-04-25 11:45:43.761',NULL,1,2,16,'QueryRoleList','/system/system-role/list','角色列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (48,'2026-04-25 11:45:44.825','2026-04-25 11:45:44.825',NULL,1,2,16,'QueryRoleTree','/system/system-role/tree','角色树结构',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (49,'2026-04-25 11:45:45.886','2026-04-25 11:45:45.886',NULL,1,2,16,'CreateRole','/system/system-role','创建角色',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (50,'2026-04-25 11:45:46.949','2026-04-25 11:45:46.949',NULL,1,2,16,'EditRole','/system/system-role/:id','编辑角色',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (51,'2026-04-25 11:45:48.003','2026-04-25 11:45:48.003',NULL,1,2,16,'DeleteRole','/system/system-role/:id','删除角色',1,'DELETE',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (52,'2026-04-25 11:48:42.184','2026-04-25 11:48:42.184',NULL,1,2,16,'QueryResourceMappingOptions','/system/resource-mapping/options','查询资源Options',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (53,'2026-04-25 11:49:44.037','2026-04-25 11:49:44.037',NULL,1,2,16,'AddRoleAssignPermissions','/system/system-role/assign-permissions','新增角色权限',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (54,'2026-04-25 13:35:31.894','2026-04-25 13:35:31.894',NULL,1,2,16,'QueryDictList','/system/dict/list','字典列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (55,'2026-04-25 13:35:32.938','2026-04-25 13:35:32.938',NULL,1,2,16,'QueryDictValueList','/system/dict/value-list','字典值列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (56,'2026-04-25 13:35:33.969','2026-04-25 13:35:33.969',NULL,1,2,16,'AddDict','/system/dict/add','创建字典',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (57,'2026-04-25 13:35:34.998','2026-04-25 13:35:34.998',NULL,1,2,16,'EditDict','/system/dict/put/:id','编辑字典',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (58,'2026-04-25 13:35:36.028','2026-04-25 13:35:36.028',NULL,1,2,16,'DelDict','/system/dict/del/:id','删除字典',1,'DELETE',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (59,'2026-04-29 16:29:51.627','2026-04-29 16:29:51.627',NULL,1,1,23,'租户账户','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (60,'2026-04-29 16:31:17.530','2026-04-29 16:31:17.530',NULL,1,2,59,'QueryRecordList','/user/tenant/account/record-list','查询账户流水记录',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (61,'2026-04-29 16:31:18.628','2026-04-29 16:31:18.628',NULL,1,2,59,'GetAccountInfo','/user/tenant/account/info','获取账户信息',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (63,'2026-04-30 11:45:06.804','2026-04-30 11:45:06.804',NULL,1,1,0,'总租户','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (64,'2026-04-30 11:45:23.646','2026-04-30 11:45:23.646',NULL,1,1,63,'租户管理','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (65,'2026-04-30 11:47:15.628','2026-04-30 11:47:15.628',NULL,1,2,64,'UpdateTenantAccountBalance','/user/adm/tenant-account/balance','修改租户余额',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (66,'2026-04-30 11:48:13.506','2026-04-30 11:48:13.506',NULL,1,2,64,'QueryTenantAccountList','/user/adm/tenant-account/list','查询租户账户列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (67,'2026-05-07 14:43:20.702','2026-05-07 14:43:20.702',NULL,1,1,63,'设备管理','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (68,'2026-05-07 14:45:45.447','2026-05-07 14:45:45.447',NULL,1,2,67,'QueryDeviceList','/online/device/list','查询设备列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (69,'2026-05-07 14:45:46.542','2026-05-07 14:45:46.542',NULL,1,2,67,'QueryDeviceDetail','/online/device/:id','查询设备详情',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (70,'2026-05-07 14:45:47.652','2026-05-07 14:45:47.652',NULL,1,2,67,'AddDevice','/online/device','新增设备',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (71,'2026-05-07 14:45:48.738','2026-05-07 14:45:48.738',NULL,1,2,67,'UpdateDevice','/online/device/:id','更新设备信息',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (72,'2026-05-07 14:45:49.828','2026-05-07 14:45:49.828',NULL,1,2,67,'DeleteDevice','/online/device/:id','删除设备',1,'DELETE',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (73,'2026-05-07 14:49:23.317','2026-05-07 14:49:23.317',NULL,1,1,63,'长连接','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (74,'2026-05-07 14:49:49.823','2026-05-07 14:49:49.823',NULL,1,2,73,'SseConnect','/online/sse/connect','SSE连接',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (75,'2026-05-20 11:44:04.420','2026-05-20 11:44:04.420',NULL,1,1,0,'配置管理','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (76,'2026-05-20 11:44:29.482','2026-05-20 11:44:29.482',NULL,1,1,75,'定价配置','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (77,'2026-05-20 11:51:22.233','2026-05-20 11:51:22.233',NULL,1,2,76,'UpdateTenantPricing','/user/tenant/pricing/update','更新定价',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (78,'2026-05-20 11:51:23.309','2026-05-20 11:51:23.309',NULL,1,2,76,'QueryTenantPricing','/user/tenant/pricing/info','查询定价详情',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (79,'2026-05-21 14:28:17.965','2026-05-21 14:28:17.965',NULL,1,2,76,'QuerySystemPricing','/user/tenant/pricing/system','查询系统定价',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (80,'2026-05-21 16:52:11.513','2026-06-22 14:53:26.421',NULL,1,1,0,'租户用户权限','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (81,'2026-05-21 16:53:43.107','2026-05-21 16:53:43.107',NULL,1,1,80,'GEO业务','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (82,'2026-05-21 22:49:46.900','2026-05-21 22:49:46.900',NULL,1,1,23,' 用户管理','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (83,'2026-05-21 22:51:17.597','2026-05-21 22:51:17.597',NULL,1,2,82,'QueryTenantUserList','/user/tenant/tenant-user/list','查询租户普通用户列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (84,'2026-05-21 22:51:18.700','2026-05-21 22:51:18.700',NULL,1,2,82,'EditTenantUser','/user/tenant/tenant-user/:user_id','编辑租户普通用户',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (85,'2026-05-21 22:51:19.804','2026-05-21 22:51:19.804',NULL,1,2,82,'CreateTenantUser','/user/tenant/tenant-user','创建租户普通用户',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (86,'2026-05-21 22:51:20.920','2026-05-21 22:51:20.920',NULL,1,2,82,'DelTenantUser','/user/tenant/tenant-user/:user_id','删除租户普通用户',1,'DELETE',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (87,'2026-05-21 22:54:28.126','2026-05-21 22:54:28.126',NULL,1,2,82,'TenantUserManage','/user/tenant/tenant-user/*','租户用户管理(通配符匹配)',1,'(GET)|(POST)|(PUT)|(DELETE)|(PATCH)',1);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (88,'2026-05-21 23:11:49.910','2026-05-21 23:11:49.910',NULL,1,2,81,'CreateAIDiagnoseTask','/geo/user/ai-diagnose-task','生成AI诊断任务',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (91,'2026-05-22 15:32:37.017','2026-05-22 15:32:37.017',NULL,1,1,23,'账户管理','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (92,'2026-05-22 15:34:01.098','2026-05-22 15:34:01.098',NULL,1,2,91,'QueryTenantUserAccount','/user/tenant/user-account/list','查询用户账户信息',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (93,'2026-05-22 15:34:02.135','2026-05-22 15:34:02.135',NULL,1,2,91,'QueryTenantUserAccountRecord','/user/tenant/user-account/record-list','查询用户账户流水记录',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (94,'2026-05-22 16:31:16.088','2026-05-22 16:31:16.088',NULL,1,2,91,'UserAccountRecharg','/user/tenant/user-account/recharge','租户为用户账户充值',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (95,'2026-05-22 23:33:07.727','2026-05-22 23:34:06.995',NULL,1,2,96,'GetTenantUserAccountInfo','/user/tenant/user-account/info','查询用户账户信息',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (96,'2026-05-22 23:34:00.983','2026-05-22 23:34:00.983',NULL,1,1,80,'账户管理','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (97,'2026-05-22 23:48:22.269','2026-06-22 14:52:58.928',NULL,1,1,80,'高风险权限','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (98,'2026-05-22 23:50:25.454','2026-09-22 16:59:56.585',NULL,1,2,97,'TenantUserWildcard','/user/tenant-user/*','User根通配符',1,'(GET)|(POST)|(PUT)|(DELETE)|(PATCH)',1);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (99,'2026-05-23 00:36:12.562','2026-09-22 17:00:01.405',NULL,1,2,97,'GeoTenantUserWildcard','/geo/tenant-user/*','Geo根通配符',1,'(POST)|(PUT)|(DELETE)|(GET)|(PATCH)',1);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (100,'2026-06-21 19:06:13.258','2026-06-21 19:06:13.258',NULL,1,1,23,'卡密管理','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (101,'2026-06-21 19:08:58.083','2026-06-21 19:08:58.083',NULL,1,2,100,'QueryRedemptionCodeList','/user/tenant/redemption-code/list','查询卡密列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (102,'2026-06-21 19:08:59.184','2026-06-21 19:08:59.184',NULL,1,2,100,'AddRedemptionCode','/user/tenant/redemption-code','生成卡密',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (103,'2026-06-21 19:09:00.275','2026-06-21 19:09:00.275',NULL,1,2,100,'DelRedemptionCode','/user/tenant/redemption-code/:id','删除卡密',1,'DELETE',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (104,'2026-06-21 22:05:14.860','2026-06-21 22:05:14.860',NULL,1,1,80,'用户云空间','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (105,'2026-06-21 22:07:59.377','2026-06-21 22:07:59.377',NULL,1,2,104,'QueryCloudFolderList','/user/tenant-user/cloud/folder/list','查询云空间目录列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (106,'2026-06-21 22:08:00.557','2026-06-21 22:08:00.557',NULL,1,2,104,'GetCloudFolderTree','/user/tenant-user/cloud/folder/tree','获取云空间目录树',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (107,'2026-06-21 22:08:01.732','2026-06-21 22:08:01.732',NULL,1,2,104,'EditCloudFolder','/user/tenant-user/cloud/folder/:id','更新云空间目录',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (108,'2026-06-21 22:08:02.907','2026-06-21 22:08:02.907',NULL,1,2,104,'AddCloudFolder','/user/tenant-user/cloud/folder','新增云空间目录',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (109,'2026-06-21 22:08:04.083','2026-06-21 22:08:04.083',NULL,1,2,104,'DelCloudFolder','/user/tenant-user/cloud/folder/:id','删除云空间目录',1,'DELETE',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (110,'2026-06-21 22:09:54.220','2026-06-21 22:09:54.220',NULL,1,2,104,'GetCloudFileCredential','/user/tenant-user/cloud/file/credential','获取云空间文件上传凭证',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (111,'2026-06-21 22:09:55.391','2026-06-21 22:09:55.391',NULL,1,2,104,'QueryCloudFileList','/user/tenant-user/cloud/file/list','获取云空间文件列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (112,'2026-06-21 22:09:56.557','2026-06-21 22:09:56.557',NULL,1,2,104,'SaveCloudFile','/user/tenant-user/cloud/file/save','保存云空间文件记录到系统',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (113,'2026-06-21 22:09:57.720','2026-06-21 22:09:57.720',NULL,1,2,104,'DelCloudFile','/user/tenant-user/cloud/file/:id','删除云空间资源',1,'DELETE',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (114,'2026-06-21 23:29:28.857','2026-06-21 23:31:44.757',NULL,1,2,104,'QueryCloudSpace','/user/tenant-user/cloud/space','查询云空间信息',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (115,'2026-07-12 23:23:41.702','2026-07-12 23:23:41.702',NULL,1,1,63,'媒体投稿','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (116,'2026-07-12 23:25:27.532','2026-07-12 23:25:27.532',NULL,1,2,115,'CreateSubmissionMedia','/geo/admin/submission-media','新增投稿媒体',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (117,'2026-07-12 23:25:28.638','2026-07-12 23:25:28.638',NULL,1,2,115,'SubmissionMediaList','/geo/admin/submission-media/list','查询投稿媒体列表(分页)',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (118,'2026-07-12 23:25:29.735','2026-07-12 23:25:29.735',NULL,1,2,115,'GetSubmissionMedia','/geo/admin/submission-media/:id','获取投稿媒体详情',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (119,'2026-07-12 23:25:30.845','2026-07-12 23:25:30.845',NULL,1,2,115,'EditSubmissionMedia','/geo/admin/submission-media/:id','编辑投稿媒体',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (120,'2026-07-12 23:25:31.945','2026-07-12 23:25:31.945',NULL,1,2,115,'DeleteSubmissionMedia','/geo/admin/submission-media/:id','删除投稿媒体',1,'DELETE',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (121,'2026-07-12 23:28:44.649','2026-07-12 23:28:44.649',NULL,1,2,115,'CreateSubmissionOption','/geo/admin/submission-option','新增投稿筛选项',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (122,'2026-07-12 23:28:45.751','2026-07-12 23:28:45.751',NULL,1,2,115,'SubmissionOptionList','/geo/admin/submission-option/list','查询投稿筛选项列表(分页)',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (123,'2026-07-12 23:28:46.853','2026-07-12 23:28:46.853',NULL,1,2,115,'SubmissionOptionAll','/geo/admin/submission-option/all','查询全部启用选项列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (124,'2026-07-12 23:28:48.151','2026-07-12 23:28:48.151',NULL,1,2,115,'GetSubmissionOption','/geo/admin/submission-option/:id','获取投稿筛选项详情',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (125,'2026-07-12 23:28:50.152','2026-07-12 23:28:50.152',NULL,1,2,115,'EditSubmissionOption','/geo/admin/submission-option/:id','编辑投稿筛选项',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (126,'2026-07-12 23:28:51.256','2026-07-12 23:28:51.256',NULL,1,2,115,'DeleteSubmissionOption','/geo/admin/submission-option/:id','删除投稿筛选项',1,'DELETE',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (127,'2026-07-13 17:14:10.602','2026-07-13 17:14:10.602',NULL,1,1,23,'GEO业务','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (128,'2026-07-13 17:43:45.571','2026-07-13 17:43:45.571',NULL,1,2,127,'tenantGeoBusiness','/geo/tenant/*','租户GEO全部业务',1,'(GET)|(PUT)|(POST)|(DELETE)|(PATCH)',1);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (129,'2026-07-13 19:22:16.466','2026-07-13 19:22:16.466',NULL,1,2,115,'ToggleSubmissionMediaStatus','/geo/admin/submission-media/:id/status','切换投稿媒体状态',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (130,'2026-07-17 14:44:36.244','2026-07-17 14:44:36.244',NULL,1,1,0,'按业务模块分类','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (131,'2026-07-17 14:44:51.357','2026-07-17 14:44:51.357',NULL,1,1,130,'GEO业务','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (132,'2026-07-17 14:46:24.136','2026-07-17 14:50:33.872',NULL,1,2,131,'GeoTenantMemberPermission','/geo/tenant-member/*','GEO业务模块租户成员权限集',1,'(GET)|(POST)|(PUT)|(DELETE)|(PATCH)',1);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (133,'2026-07-17 16:36:07.271','2026-07-17 16:36:07.271',NULL,1,2,16,'QueryTenantUserDept','/user/tenant-user/user/dept','查询用户所属租户与部门',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (134,'2026-07-18 21:25:31.632','2026-07-18 21:25:31.632',NULL,1,2,127,'CreateAccountPassword','/geo/tenant/account-password','新增账号密码',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (135,'2026-07-18 21:25:32.732','2026-07-18 21:25:32.732',NULL,1,2,127,'EditAccountPassword','/geo/tenant/account-password/:id','编辑账号密码',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (136,'2026-07-18 21:25:33.821','2026-07-18 21:25:33.821',NULL,1,2,127,'DeleteAccountPassword','/geo/tenant/account-password/:id','删除账号密码',1,'DELETE',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (137,'2026-07-18 21:25:34.911','2026-07-18 21:25:34.911',NULL,1,2,127,'GetAccountPassword','/geo/tenant/account-password/:id','查询账号密码详情',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (138,'2026-07-18 21:25:36.005','2026-07-18 21:25:36.005',NULL,1,2,127,'AccountPasswordList','/geo/tenant/account-password/list','查询账号密码列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (139,'2026-07-26 09:58:51.186','2026-07-26 09:58:51.186',NULL,1,1,0,'意境AI','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (140,'2026-07-26 09:59:14.375','2026-07-26 09:59:32.740',NULL,1,1,139,'普通租户权限集','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (141,'2026-07-26 09:59:25.716','2026-07-26 09:59:25.716',NULL,1,1,139,'总租户权限集','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (142,'2026-07-26 10:00:54.189','2026-07-26 10:00:54.189',NULL,1,2,140,'AicreationTenantSet','/aicreation/tenant/*','意境AI租户权限泛集',1,'(POST)|(PUT)|(DELETE)|(PATCH)|(GET)',1);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (143,'2026-07-26 10:04:55.933','2026-07-26 10:14:58.382',NULL,1,2,150,'AddProvider','/aicreation/admin/provider','新增渠道',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (144,'2026-07-26 10:04:56.999','2026-07-26 10:15:03.540',NULL,1,2,150,'BatchQeuryProviderBalance','/aicreation/admin/provider/balance','批量查询渠道余额',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (145,'2026-07-26 10:04:58.058','2026-07-26 10:15:07.645',NULL,1,2,150,'EditProvider','/aicreation/admin/provider/:id','编辑渠道',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (146,'2026-07-26 10:04:59.113','2026-07-26 10:15:19.323',NULL,1,2,150,'UpdateProviderStatus','/aicreation/admin/provider/:id/status','切换渠道状态',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (147,'2026-07-26 10:05:00.173','2026-07-26 10:15:24.368',NULL,1,2,150,'DelProvider','/aicreation/admin/provider/:id','删除渠道',1,'DELETE',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (148,'2026-07-26 10:05:01.232','2026-07-26 10:15:30.050',NULL,1,2,150,'QeuryProviderList','/aicreation/admin/provider/list','查询渠道列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (149,'2026-07-26 10:05:02.286','2026-07-26 10:15:35.339',NULL,1,2,150,'QeuryProviderDetail','/aicreation/admin/provider/:id','获取渠道详情',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (150,'2026-07-26 10:14:48.147','2026-07-26 10:14:48.147',NULL,1,1,141,'渠道管理','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (151,'2026-07-26 10:15:58.253','2026-07-26 10:15:58.253',NULL,1,1,141,'模型管理','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (152,'2026-07-26 10:20:32.107','2026-07-26 10:20:32.107',NULL,1,2,151,'AddModel','/aicreation/admin/model','新增模型',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (153,'2026-07-26 10:20:33.178','2026-07-26 10:20:33.178',NULL,1,2,151,'EditModel','/aicreation/admin/model/:id','编辑模型',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (154,'2026-07-26 10:20:34.261','2026-07-26 10:20:34.261',NULL,1,2,151,'UpdateModelStatus','/aicreation/admin/model/:id/status','切换模型状态',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (155,'2026-07-26 10:20:35.332','2026-07-26 10:20:35.332',NULL,1,2,151,'DelModel','/aicreation/admin/model/:id','删除模型',1,'DELETE',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (156,'2026-07-26 10:20:36.397','2026-07-26 10:20:36.397',NULL,1,2,151,'QueryModelList','/aicreation/admin/model/list','查询模型列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (157,'2026-07-26 10:20:37.468','2026-07-26 10:20:37.468',NULL,1,2,151,'QueryModelDetail','/aicreation/admin/model/:id','获取模型详情',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (158,'2026-07-26 10:21:58.353','2026-07-26 10:21:58.353',NULL,1,2,151,'AddModelProvider','/aicreation/admin/model-provider','新增映射',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (159,'2026-07-26 10:21:59.433','2026-07-26 10:21:59.433',NULL,1,2,151,'EditModelProvider','/aicreation/admin/model-provider/:id','编辑映射',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (160,'2026-07-26 10:22:00.525','2026-07-26 10:22:00.525',NULL,1,2,151,'SwitchModelProviderStatus','/aicreation/admin/model-provider/:id/toggle','切换映射启用',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (161,'2026-07-26 10:22:01.601','2026-07-26 10:22:01.601',NULL,1,2,151,'DelModelProvider','/aicreation/admin/model-provider/:id','删除映射',1,'DELETE',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (162,'2026-07-26 10:22:03.316','2026-07-26 10:22:03.316',NULL,1,2,151,'QueryModelProvider','/aicreation/admin/model-provider/list','查询映射列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (163,'2026-07-26 10:22:19.743','2026-07-26 10:22:19.743',NULL,1,1,141,'功能管理','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (164,'2026-07-26 10:24:30.320','2026-07-26 10:24:30.320',NULL,1,2,163,'AddModule','/aicreation/admin/module','新增功能',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (165,'2026-07-26 10:24:31.402','2026-07-26 10:24:31.402',NULL,1,2,163,'EditModule','/aicreation/admin/module/:id','编辑功能',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (166,'2026-07-26 10:24:32.488','2026-07-26 10:24:32.488',NULL,1,2,163,'UpdateModuleStatus','/aicreation/admin/module/:id/status','切换功能状态',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (167,'2026-07-26 10:24:34.313','2026-07-26 10:24:34.313',NULL,1,2,163,'DelModule','/aicreation/admin/module/:id','删除功能',1,'DELETE',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (168,'2026-07-26 10:24:36.318','2026-07-26 10:24:36.318',NULL,1,2,163,'QueryModuleList','/aicreation/admin/module/list','查询功能列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (169,'2026-07-26 10:24:38.061','2026-07-26 10:24:38.061',NULL,1,2,163,'QueryModuleDetail','/aicreation/admin/module/:id','获取功能详情',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (170,'2026-07-26 10:25:30.116','2026-07-26 10:25:30.116',NULL,1,2,163,'AddModuleModel','/aicreation/admin/module-model','新增白名单',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (171,'2026-07-26 10:25:31.195','2026-07-26 10:25:31.195',NULL,1,2,163,'EditModuleModel','/aicreation/admin/module-model/:id','编辑白名单',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (172,'2026-07-26 10:25:32.289','2026-07-26 10:25:32.289',NULL,1,2,163,'DelModuleModel','/aicreation/admin/module-model/:id','删除白名单',1,'DELETE',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (173,'2026-07-26 10:25:34.325','2026-07-26 10:25:34.325',NULL,1,2,163,'QeuryModuleModelList','/aicreation/admin/module-model/list','查询白名单列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (174,'2026-07-26 10:25:54.389','2026-07-26 10:26:04.584',NULL,1,1,141,'租户定价管理','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (175,'2026-07-26 10:28:09.113','2026-07-26 10:28:09.113',NULL,1,2,174,'AddTenant','/aicreation/admin/tenant','新增租户定价配置',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (176,'2026-07-26 10:28:10.179','2026-07-26 10:28:10.179',NULL,1,2,174,'EditTenant','/aicreation/admin/tenant/:id','编辑租户定价配置',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (177,'2026-07-26 10:28:11.242','2026-07-26 10:28:11.242',NULL,1,2,174,'DelTenant','/aicreation/admin/tenant/:id','删除',1,'DELETE',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (178,'2026-07-26 10:28:12.315','2026-07-26 10:28:12.315',NULL,1,2,174,'UpdateTenantStatus','/aicreation/admin/tenant/:id/status','切换状态(禁用=回退系统价)',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (179,'2026-07-26 10:28:14.302','2026-07-26 10:28:14.302',NULL,1,2,174,'QueryTenantDetail','/aicreation/admin/tenant/:id','获取详情',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (180,'2026-07-26 10:28:16.304','2026-07-26 10:28:16.304',NULL,1,2,174,'QueryTenantList','/aicreation/admin/tenant/list','查询列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (181,'2026-07-26 10:29:14.664','2026-07-26 10:29:14.664',NULL,1,2,174,'AddTenantModelPrice','/aicreation/admin/tenant-model-price','新增倍率覆盖',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (182,'2026-07-26 10:29:15.771','2026-07-26 10:29:15.771',NULL,1,2,174,'EditTenantModelPrice','/aicreation/admin/tenant-model-price/:id','编辑倍率覆盖',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (183,'2026-07-26 10:29:16.851','2026-07-26 10:29:16.851',NULL,1,2,174,'DelTenantModelPrice','/aicreation/admin/tenant-model-price/:id','删除倍率覆盖',1,'DELETE',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (184,'2026-07-26 10:29:17.932','2026-07-26 10:29:17.932',NULL,1,2,174,'QueryTenantModelPrice','/aicreation/admin/tenant-model-price/list','查询列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (185,'2026-07-26 10:29:19.023','2026-07-26 10:29:19.023',NULL,1,2,174,'QueryTenantModelPriceDetail','/aicreation/admin/tenant-model-price/:id','获取详情',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (186,'2026-07-26 14:32:55.217','2026-07-26 14:33:08.164',NULL,1,2,64,'GetTenantList','/user/adm/tenant/list','获取租户列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (187,'2026-07-26 21:59:38.953','2026-07-26 21:59:38.953',NULL,1,1,139,'租户用户权限集','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (188,'2026-07-26 22:02:58.611','2026-07-26 22:09:13.134',NULL,1,2,187,'AicreationTenantUserSet','/aicreation/tenant-user/*','意境AI租户用户权限泛集',1,'(GET)|(PUT)|(POST)|(DELETE)|(PATCH)',1);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (189,'2026-09-22 16:59:13.986','2026-09-22 17:00:06.035',NULL,1,2,97,'AISitebuilderWildcard','/sitebuilder/tenant-user/*','AI建站根通配符',1,'(POST)|(PUT)|(DELETE)|(GET)|(PATCH)',1);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (190,'2026-10-06 10:01:10.521','2026-10-06 10:01:10.521',NULL,1,2,131,'AIDiagnoseTaskGroup','/geo/ai-diagnose-task/*','AI诊断任务路由组',1,'(GET)|(POST)|(PUT)|(PATCH)|(DELETE)',1);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (191,'2026-10-06 10:30:16.881','2026-10-06 10:30:16.881',NULL,1,1,130,'账户相关','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (192,'2026-10-06 10:31:10.346','2026-10-06 10:31:10.346',NULL,1,2,191,'QueryPricingInfo','/user/pricing/info','查询定价信息',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (193,'2026-10-13 14:45:05.123','2026-10-13 14:46:31.786',NULL,1,1,23,'客户通知管理','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (194,'2026-10-13 14:46:24.232','2026-10-13 14:47:58.447',NULL,1,2,193,'CustomerNotificationUnread','/system/customer/notification/unread','查询未读通知',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (195,'2026-10-13 14:47:11.453','2026-10-13 14:47:52.580',NULL,1,2,193,'CustomerNotificationList','/system/customer/notification/list','查询通知列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (196,'2026-10-13 14:47:44.934','2026-10-13 14:47:44.934',NULL,1,2,193,'CustomerNotificationDetail','/system/customer/notification/detail/:id','查询通知详情',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (197,'2026-10-20 19:47:06.991','2026-10-20 19:47:06.991',NULL,1,1,130,'AI建站业务','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (198,'2026-10-20 19:50:53.632','2026-10-20 19:52:26.261',NULL,1,2,202,'QuerySiteAnalyticsOverview','/sitebuilder/site/analytics/overview/:id','查询概览数据',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (199,'2026-10-20 19:50:54.729','2026-10-20 19:52:31.396',NULL,1,2,202,'QuerySiteAnalyticsTrend','/sitebuilder/site/analytics/trend/:id','查询每日趋势',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (200,'2026-10-20 19:50:56.139','2026-10-20 19:52:37.046',NULL,1,2,202,'QuerySiteAnalyticsBreakdown','/sitebuilder/site/analytics/breakdown/:id','查询统计分布数据',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (201,'2026-10-20 19:50:57.254','2026-10-20 19:52:43.381',NULL,1,2,202,'QuerySiteAnalyticsQuality','/sitebuilder/site/analytics/quality/:id','查询请求质量',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (202,'2026-10-20 19:51:12.227','2026-10-20 19:51:12.227',NULL,1,1,197,'站点统计','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (203,'2026-10-21 13:50:46.636','2026-10-21 13:50:46.636',NULL,1,1,130,'仪表盘数据','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (204,'2026-10-21 13:54:27.468','2026-10-21 13:54:27.468',NULL,1,2,203,'QueryUserDashboardContext','/user/dashboard/context','根据认证角色返回仪表盘类型',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (205,'2026-10-21 13:54:28.553','2026-10-21 13:54:28.553',NULL,1,2,203,'QueryUserDashboardOverview','/user/dashboard/overview','查询账户概览',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (206,'2026-10-21 13:54:29.624','2026-10-21 13:54:29.624',NULL,1,2,203,'QueryGeoDashboardOverview','/geo/dashboard/overview','查询诊断发布统计',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (207,'2026-10-21 13:54:30.695','2026-10-21 13:54:30.695',NULL,1,2,203,'QueryAicreationDashboardOverview','/aicreation/dashboard/overview','查询创作统计',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (208,'2026-10-21 13:54:31.766','2026-10-21 13:54:31.766',NULL,1,2,203,'QuerySitebuilderDashboardOverview','/sitebuilder/dashboard/overview','查询建站统计',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (209,'2026-10-23 00:17:29.813','2026-10-23 00:17:29.813',NULL,1,2,203,'QueryCustomerNotificationBanner','/system/customer/notification/banner','查询最新未读顶部通知',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (210,'2026-10-23 10:41:20.901','2026-10-23 10:43:32.612',NULL,1,2,202,'QuerySiteAnalyticsEvents','/sitebuilder/site/analytics/events/:id','查询站点访问明细',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (211,'2026-11-10 15:03:17.765','2026-11-10 15:03:17.765',NULL,1,2,131,'UpdateGeoAiDiagnoseTaskAdminCancel','/geo/ai-diagnose-task/admin-cancel','管理员取消诊断任务',1,'PUT',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (212,'2026-11-14 23:51:41.676','2026-11-14 23:51:41.676',NULL,1,1,130,'SEO诊断','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (213,'2026-11-14 23:52:25.409','2026-11-14 23:52:25.409',NULL,1,2,212,'CreateSeoDiagnoseTaskCreate','/geo/seo-diagnose/task/create','创建检测任务',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (214,'2026-11-14 23:52:26.338','2026-11-14 23:52:26.338',NULL,1,2,212,'QuerySeoDiagnoseTaskList','/geo/seo-diagnose/task/list','查询检测记录',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (215,'2026-11-14 23:52:27.520','2026-11-14 23:52:27.520',NULL,1,2,212,'QuerySeoDiagnoseTaskDetail','/geo/seo-diagnose/task/detail/:id','查询任务详情及报告',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (216,'2026-11-14 23:52:28.474','2026-11-14 23:52:28.474',NULL,1,2,212,'QueryGeoSeoDiagnoseOptions','/geo/seo-diagnose/options','查询检测选项',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (217,'2026-11-26 22:48:23.381','2026-11-26 22:48:23.381',NULL,1,1,130,'专项诊断','','',1,'',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (218,'2026-11-26 22:53:54.247','2026-11-26 22:53:54.247',NULL,1,2,217,'CreateGeoSpecialDiagnosisTasks','/geo/special-diagnosis/tasks','发起专项诊断',1,'POST',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (219,'2026-11-26 22:53:55.205','2026-11-26 22:53:55.205',NULL,1,2,217,'QueryGeoSpecialDiagnosisTasks','/geo/special-diagnosis/tasks','查询专项诊断报告列表',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (220,'2026-11-26 22:53:56.753','2026-11-26 22:55:54.811',NULL,1,2,217,'QuerySpecialDiagnosisTasksWords','/geo/special-diagnosis/tasks/:id/words/:word_id','查询批次详情和逐词进度',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (221,'2026-11-26 22:53:57.670','2026-11-26 22:53:57.670',NULL,1,2,217,'QueryGeoSpecialDiagnosisKeywords','/geo/special-diagnosis/keywords','查询可选关键词',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (222,'2026-11-26 22:53:58.591','2026-11-26 22:53:58.591',NULL,1,2,217,'QueryGeoSpecialDiagnosisPricing','/geo/special-diagnosis/pricing','查询单价和可用算力',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (223,'2026-11-26 22:56:41.211','2026-11-26 22:56:41.211',NULL,1,2,217,'QueryGeoSpecialDiagnosisTasksByID','/geo/special-diagnosis/tasks/:id','查询批次详情和逐词进度',1,'GET',0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (305,'2026-12-03 07:29:11.928','2026-12-03 07:29:11.928',NULL,0,1,130,'素材管理','','素材功能模块：关键词、选题、企业知识库、AI 蒸馏拓展及图库',1,NULL,0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (306,'2026-12-03 07:29:11.928','2026-12-03 07:29:11.928',NULL,0,1,130,'文章创作','','文章创作功能模块',1,NULL,0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (307,'2026-12-03 07:29:11.928','2026-12-03 07:29:11.928',NULL,0,1,130,'媒体资源发布','','媒体发布功能模块：自有媒体、智能发布及媒体资源',1,NULL,0);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (308,'2026-12-03 07:29:11.929','2026-12-03 07:29:11.929',NULL,2,2,305,'GeoMaterialGroup','/geo/material/*','GEO 素材管理路由组（关键词、选题、企业知识库及 AI 蒸馏拓展）',1,'(GET)|(POST)|(PUT)|(PATCH)|(DELETE)',1);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (309,'2026-12-03 07:29:11.929','2026-12-03 07:29:11.929',NULL,1,2,305,'UserMaterialCloudGroup','/user/material/cloud/*','企业画像图库路由组',1,'(GET)|(POST)|(PUT)|(DELETE)',1);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (310,'2026-12-03 07:29:11.930','2026-12-03 07:29:11.930',NULL,0,2,306,'GeoArticleCreationGroup','/geo/creation/*','文章创作路由组（创作模板、文章分类、AI 创作及文章管理）',1,'(GET)|(POST)|(PUT)|(DELETE)',1);
INSERT INTO `sourcebuild-geo-resource-mapping` VALUES (311,'2026-12-03 07:29:11.930','2026-12-03 07:29:11.930',NULL,0,2,307,'GeoMediaReleaseGroup','/geo/media-release/*','媒体发布路由组（自有媒体、智能发布及媒体资源）',1,'(GET)|(POST)|(PUT)|(DELETE)',1);
/*!40000 ALTER TABLE `sourcebuild-geo-resource-mapping` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-system-menu`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-system-menu` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `number` int NOT NULL COMMENT '排序',
  `name` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `addr` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `path` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `icon_type` tinyint NOT NULL COMMENT '图标类型 0:无图标 1:本地图标 2:iconfont图标',
  `icon` varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `type` tinyint NOT NULL COMMENT '类型 1:目录 2:菜单 3:按钮权限',
  `show` tinyint NOT NULL COMMENT '是否显示 1:Y 2:N',
  `cache` tinyint NOT NULL COMMENT '是否缓存 1:Y 2:N',
  `status` tinyint NOT NULL COMMENT '状态 1:启用 2:禁用',
  `parent_id` bigint NOT NULL COMMENT '父级id',
  `route_name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `short_name` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `resource_name` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  `describe` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_system_menu_deleted_at` (`deleted_at`)
) ENGINE=InnoDB AUTO_INCREMENT=283 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_estonian_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-system-menu` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-system-menu` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-system-menu` VALUES (2,'2024-09-05 10:46:56.972','2025-11-21 15:48:09.305',NULL,2,'系统管理','','',1,'m-system-settings',1,1,1,1,0,'pushTemplate','系统',NULL,NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (5,'2024-09-05 11:24:14.848','2026-04-23 16:15:40.058',NULL,200,'菜单列表','/admin/system/menusManage/menu','/src/views/system/menusManage/menus/index.vue',1,'m-menu',2,1,2,1,166,'menu','','',NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (6,'2024-09-05 11:29:20.605','2026-04-23 16:13:16.092',NULL,14,'菜单角色','/admin/system/menusManage/menu-role','/src/views/system/menusManage/roleMenu/index.vue',1,'m-role-menu',2,1,2,1,166,'menu-role','','',NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (7,'2024-09-05 11:30:18.943','2026-04-30 00:41:40.912',NULL,10,'角色列表','/admin/system/roleManage/role','/src/views/system/roleManage/role/index.vue',1,'m-role',2,1,2,1,193,'role','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (16,'2024-09-07 09:27:30.049','2026-04-23 16:14:12.238',NULL,400,'系统字典','/admin/system/dict','/src/views/system/dict/index.vue',1,'m-dict',2,1,1,1,2,'dict','',NULL,NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (54,'2025-04-24 11:51:22.208','2026-06-23 03:28:46.346',NULL,20,'系统配置','','',1,'m-conf-item',1,1,1,1,0,'','配置','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (58,'2025-05-13 05:06:56.655','2025-11-20 23:29:25.471',NULL,30,'文件管理','','',1,'m-file',1,1,1,1,0,'','文件',NULL,NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (59,'2025-05-13 05:08:15.911','2026-06-12 14:57:55.788',NULL,1,'文件管理','/admin/documentCenter','/src/views/documentCenter/index.vue',1,'m-file-manage',2,1,1,1,58,'documentCenter','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (71,'2025-06-04 16:17:05.890','2026-09-09 16:25:42.635',NULL,86,'实名认证','/admin/idAuthConfig','/src/views/settings/idAuthConfig/index.vue',1,'m-conf',2,2,2,1,54,'idAuthConfig','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (72,'2025-06-06 12:49:27.522','2026-09-09 16:26:37.588',NULL,29,'应用管理','','',1,'m-app',1,2,1,1,0,'','应用','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (73,'2025-06-06 12:50:17.464','2025-11-20 23:29:02.840',NULL,1,'微信公众号','','',1,'m-wx-app',1,1,1,1,72,'','',NULL,NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (74,'2025-06-06 12:54:17.944','2025-11-20 23:29:16.194',NULL,1,'菜单设置','/admin/applicationManage/wechatWeb','/src/views/applicationManage/wechatWeb/menuSetting.vue',0,'auth',2,1,2,1,73,'wechatWebMenuSetting','',NULL,NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (86,'2025-06-16 18:09:31.753','2025-11-20 23:27:55.506',NULL,1,'IP管控','/admin/systemSafety/IPLimit','/src/views/systemSafety/IPLimit/index.vue',1,'m-ip-safety',2,1,2,1,87,'IPLimit','',NULL,NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (87,'2025-06-16 18:57:39.575','2025-11-20 23:27:49.523',NULL,25,'系统安全','','',1,'m-safety',1,1,1,1,0,'','安全',NULL,NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (89,'2025-06-22 23:39:10.545','2026-09-09 16:25:21.853',NULL,85,'客服配置','/admin/customerService','/src/views/settings/customerService/index.vue',1,'m-conf',2,2,2,1,54,'customerService','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (90,'2025-06-30 22:08:41.388','2026-09-24 20:58:55.132',NULL,55,'城市管理','','',1,'m-city',1,1,1,1,0,'','城市','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (91,'2025-06-30 22:27:18.237','2025-11-20 23:31:02.889',NULL,1,'城市管理','/admin/cityManage/city','/src/views/cityManage/city/index.vue',1,'m-city-manage',2,1,2,1,90,'cityManage','',NULL,NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (95,'2025-08-16 01:01:53.285','2026-06-23 03:27:48.866',NULL,84,'对象存储','/admin/settings/storage','/src/views/settings/storage/index.vue',1,'m-conf',2,1,2,1,54,'storage','',NULL,NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (98,'2025-08-31 03:47:24.556','2025-11-20 23:24:05.098',NULL,7,'服务监控','/admin/operation/serviceStatus','/src/views/operation/serviceStatus/index.vue',1,'m-s-monitor',2,1,2,1,99,'serviceStatus','',NULL,NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (99,'2025-08-31 22:49:25.388','2026-02-01 04:15:54.619',NULL,22,'运维管理','','',1,'m-operations',1,1,1,1,0,'','运维',NULL,NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (103,'2025-09-03 01:53:04.862','2026-06-23 03:27:59.414',NULL,20,'网关配置','/admin/gatewayConfig','/src/views/settings/gatewayConfig/index.vue',1,'m-conf',2,1,2,1,54,'gatewayConfig','',NULL,NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (107,'2025-11-20 23:26:36.544','2026-09-09 16:24:53.241',NULL,82,'商品条码查询','/admin/goodsBarcodeQuery','/src/views/settings/goodsBarcodeQuery/index.vue',1,'m-conf',2,2,2,1,54,'goodsBarcodeQuery','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (110,'2025-11-20 23:34:06.259','2025-11-20 23:34:15.727',NULL,3000,'租户管理','','',1,'m-tenant',1,1,1,1,0,'','租户',NULL,NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (111,'2025-11-20 23:35:16.749','2026-05-14 10:36:26.901',NULL,10,'租户管理','/admin/tenant/tenantManage','/src/views/tenant/tenantManage/index.vue',1,'m-tenant-manage',2,1,2,1,110,'tenantManage','',NULL,NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (127,'2025-12-18 22:36:49.252','2025-12-18 22:36:49.252',NULL,100,'登录配置','/admin/loginMethod','/src/views/settings/loginMethod/index.vue',1,'m-conf',2,1,2,1,54,'loginMethod','',NULL,NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (139,'2026-01-27 07:08:27.795','2026-04-23 16:07:26.408',NULL,5,'用户管理','','',1,'m-multiple-user',1,1,1,1,2,'','用户','',NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (140,'2026-01-27 07:10:59.347','2026-04-23 16:09:32.020',NULL,10,'用户列表','/admin/system/user/users','/src/views/system/user/users/index.vue',1,'m-tenant-manage',2,1,2,1,139,'users','','',NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (141,'2026-01-29 23:05:32.328','2026-04-23 16:09:43.192',NULL,5,'登录记录','/admin/system/user/loginRecord','/src/views/system/user/loginRecord/index.vue',1,'m-loginRecord',2,1,1,1,139,'loginRecord','','',NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (142,'2026-02-02 02:01:23.688','2026-02-02 02:03:58.606',NULL,2300,'企业管理','','',1,'m-enterprise',1,1,1,1,0,'','企业',NULL,NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (143,'2026-02-02 14:05:54.282','2026-04-29 16:39:13.924',NULL,115,'部门管理','/admin/enterprise/dept','/src/views/enterprise/dept/index.vue',1,'m-dept',2,1,2,1,142,'dept','',NULL,NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (144,'2026-02-02 22:07:40.859','2026-04-29 16:39:16.520',NULL,100,'人员管理','/admin/enterprise/member','/src/views/enterprise/member/index.vue',1,'m-user',2,1,2,1,142,'member','',NULL,NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (146,'2026-04-15 10:21:12.003','2026-04-23 17:29:04.955',NULL,10,'权限策略','','',1,'m-operations',1,1,1,1,2,'','','',NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (147,'2026-04-15 10:22:58.004','2026-04-15 10:29:24.499',NULL,1,'资源映射','/admin/system/permissionManage/resourcesMapping','/src/views/system/permissionManage/resourcesMapping/index.vue',1,'m-api-resource',2,1,2,1,146,'resourcesMapping','',NULL,NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (166,'2026-04-23 16:11:30.904','2026-06-07 17:54:28.544',NULL,300,'菜单管理','','',1,'m-goods-categories',1,1,1,1,2,'','','',NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (173,'2026-04-24 17:00:49.072','2026-04-24 17:00:49.072',NULL,1,'unban','','',0,'',3,1,0,1,144,'','','DeptMemberUnban','解封');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (174,'2026-04-24 17:21:23.120','2026-04-24 17:21:23.120',NULL,1,'edit','','',0,'',3,1,0,1,144,'','','EditDeptMember','修改');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (175,'2026-04-24 17:21:35.592','2026-04-24 17:21:35.592',NULL,1,'delete','','',0,'',3,1,0,1,144,'','','DeleteDeptMember','删除');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (176,'2026-04-25 11:00:21.643','2026-04-25 11:00:21.643',NULL,1,'add','','',0,'',3,1,0,1,5,'','','AddMenu','新增');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (177,'2026-04-25 11:00:37.916','2026-04-25 11:00:37.916',NULL,1,'edit','','',0,'',3,1,0,1,5,'','','EditMenu','修改');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (178,'2026-04-25 11:00:52.071','2026-04-25 11:00:52.071',NULL,1,'delete','','',0,'',3,1,0,1,5,'','','DelMenu','删除');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (179,'2026-04-25 11:01:23.201','2026-04-25 11:01:23.201',NULL,1,'number','','',0,'',3,1,0,1,5,'','','UpdateMenuNumber','修改排序');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (180,'2026-04-25 11:41:19.912','2026-04-25 11:41:19.912',NULL,1,'ban','','',0,'',3,1,0,1,144,'','','DeptMemberBan','封号');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (181,'2026-04-25 11:46:14.461','2026-04-25 11:46:14.461',NULL,1,'add','','',0,'',3,1,0,1,7,'','','CreateRole','新增');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (182,'2026-04-25 11:46:27.605','2026-04-25 11:46:27.605',NULL,1,'edit','','',0,'',3,1,0,1,7,'','','EditRole','修改');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (183,'2026-04-25 11:46:36.853','2026-04-25 11:46:36.853',NULL,1,'delete','','',0,'',3,1,0,1,7,'','','DeleteRole','删除');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (184,'2026-04-25 11:47:37.549','2026-04-25 11:47:37.549',NULL,1,'list','','',0,'',3,1,0,1,7,'','','QueryRoleList','列表');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (185,'2026-04-25 11:51:13.655','2026-04-25 11:51:13.655',NULL,1,'permissions','','',0,'',3,1,0,1,7,'','','AddRoleAssignPermissions','权限策略');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (186,'2026-04-25 13:36:28.103','2026-04-25 13:36:28.103',NULL,1,'list','','',0,'',3,1,0,1,16,'','','QueryDictList','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (187,'2026-04-25 13:36:59.141','2026-04-25 13:36:59.141',NULL,1,'dictValue','','',0,'',3,1,0,1,16,'','','QueryDictValueList','查询字典值列表');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (188,'2026-04-25 14:01:19.321','2026-04-25 14:01:19.321',NULL,1,'edit','','',0,'',3,1,0,1,16,'','','EditDict','修改');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (189,'2026-04-25 14:01:27.314','2026-04-25 14:01:27.314',NULL,1,'delete','','',0,'',3,1,0,1,16,'','','DelDict','删除');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (190,'2026-04-25 14:09:01.125','2026-04-25 14:09:01.125',NULL,1,'add','','',0,'',3,1,0,1,16,'','','AddDict','新增');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (191,'2026-04-25 14:25:48.672','2026-04-25 14:25:48.672',NULL,1,'list','','',0,'',3,1,0,1,5,'','','QueryAllMenus','列表');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (192,'2026-04-29 16:38:55.963','2026-04-29 16:39:36.700',NULL,5,'账户管理','/admin/enterprise/account','/src/views/enterprise/account/index.vue',1,'m-finance',2,1,2,1,142,'enterpriseAccount','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (193,'2026-04-30 00:37:34.638','2026-04-30 00:38:29.328',NULL,250,'角色管理','','',1,'m-role',1,1,1,1,2,'','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (194,'2026-04-30 00:41:26.442','2026-04-30 00:45:50.868',NULL,5,'角色继承','/admin/system/roleManage/roleInheritance','/src/views/system/roleManage/roleInheritance/index.vue',1,'m-strategy',2,1,2,1,193,'roleInheritance','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (195,'2026-04-30 10:24:35.921','2026-04-30 11:33:16.473',NULL,1,'租户账户管理','/admin/tenant/accountManage','/src/views/tenant/accountManage/index.vue',1,'m-account',2,1,2,1,110,'tenantAccountManage','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (196,'2026-05-06 10:53:42.985','2026-05-06 11:02:36.957',NULL,4000,'设备管理','','',1,'m-device',1,1,1,1,0,'','设备','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (197,'2026-05-06 11:12:39.353','2026-05-06 11:14:57.855',NULL,1,'设备管理','/admin/device/deviceManage','/src/views/device/deviceManage/index.vue',1,'m-device-manage',2,1,2,1,196,'deviceManage','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (198,'2026-05-14 14:33:58.309','2026-05-14 14:44:06.090',NULL,5000,'AI诊断','','',1,'m-aiDiagnosis',1,1,1,1,0,'','诊断','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (199,'2026-05-14 14:35:03.064','2026-05-21 16:08:40.907',NULL,10,'AI可见度诊断','/biz/diagnosis/aiDiagnosis','/src/views/biz/diagnosis/aiDiagnosis/index.vue',1,'m-aiDiagnosis-1',2,1,2,1,198,'aiDiagnosis','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (200,'2026-05-14 14:50:25.080','2026-11-15 11:18:29.848',NULL,9,'AI诊断报告','/biz/diagnosis/aiDiagnosisReport','/src/views/biz/diagnosis/aiDiagnosisReport/index.vue',1,'m-diagnosticReport',2,1,2,1,198,'aiDiagnosisReport','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (201,'2026-05-16 11:57:37.794','2026-05-16 11:57:43.809',NULL,200,'AI配置','/admin/aiConfig','/src/views/settings/aiConfig/index.vue',1,'m-conf',2,1,2,1,54,'aiConfig','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (202,'2026-05-20 10:19:34.498','2026-05-20 10:19:48.242',NULL,150,'定价配置','/admin/pricing','/src/views/settings/pricing/index.vue',1,'m-conf',2,1,2,1,54,'pricing','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (203,'2026-05-20 11:52:14.560','2026-05-20 11:52:14.560',NULL,1,'tenantPricing','','',0,'',3,1,0,1,202,'','','QueryTenantPricing','租户定价');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (204,'2026-05-21 22:29:27.225','2026-05-21 22:35:19.497',NULL,2500,'用户管理','','',1,'m-user-manage',1,1,1,1,0,'','用户','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (205,'2026-05-21 22:39:11.565','2026-05-22 15:17:32.942',NULL,20,'用户管理','/admin/user/userManage','/src/views/user/userManage/index.vue',1,'m-user-manages',2,1,2,1,204,'userManage','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (206,'2026-05-22 14:07:23.951','2026-05-22 14:23:09.677',NULL,1,'GetAccountInfo','','',0,'',3,1,0,1,195,'','','GetAccountInfo','获取租户账户信息');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (207,'2026-05-22 15:17:28.789','2026-05-22 15:17:28.789',NULL,10,'账户管理','/admin/user/userAccount','/src/views/user/userAccount/index.vue',1,'m-finance',2,1,2,1,204,'userAccount','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (208,'2026-05-22 16:31:57.100','2026-05-22 16:31:57.100',NULL,1,'recharge','','',0,'',3,1,0,1,207,'','','UserAccountRecharg','充值');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (209,'2026-05-22 23:35:26.673','2026-05-22 23:35:26.673',NULL,1,'AccountInfo','','',0,'',3,1,0,1,199,'','','GetTenantUserAccountInfo','用户账户信息');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (210,'2026-05-28 11:39:47.242','2026-05-28 11:40:10.991',NULL,250,'AI提示词配置','/admin/promptConfig','/src/views/settings/promptConfig/index.vue',1,'m-conf',2,1,2,1,54,'promptConfig','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (211,'2026-06-07 17:55:12.931','2026-06-07 17:55:12.931',NULL,1,'AI诊断报告详情','/biz/diagnosis/aiDiagnosisReportDetail','/src/views/biz/diagnosis/aiDiagnosisReportDetail/index.vue',0,'m-diagnosticReport',2,2,2,1,198,'aiDiagnosisReportDetail','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (212,'2026-06-18 00:48:46.753','2026-06-18 01:10:25.663',NULL,4500,'素材管理','','',1,'m-material',1,1,1,1,0,'','素材','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (213,'2026-06-18 01:16:20.728','2026-06-18 01:16:20.728',NULL,10,'关键词','/biz/material/keyword','/src/views/biz/material/keyword/index.vue',1,'m-keyword',2,1,2,1,212,'keyword','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (214,'2026-06-18 01:26:44.860','2026-06-18 01:26:44.860',NULL,7,'选题','/biz/material/topics','/src/views/biz/material/topics/index.vue',1,'m-topics',2,1,2,1,212,'topics','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (215,'2026-06-18 01:30:38.633','2026-06-18 01:40:10.450',NULL,5,'企业知识库','/biz/material/knowledgeBase','/src/views/biz/material/knowledgeBase/index.vue',1,'m-knowledge-base',2,1,2,1,212,'knowledgeBase','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (216,'2026-06-18 01:39:04.785','2026-09-12 11:55:45.144',NULL,2,'企业云空间','/biz/material/gallery','/src/views/biz/material/gallery/index.vue',1,'m-gallery',2,1,2,1,212,'gallery','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (217,'2026-06-20 09:51:40.827','2026-06-20 13:41:13.780',NULL,1,'账户信息','/biz/user/accountInfo','/src/views/biz/accountInfo/index.vue',1,'m-user-manages',2,2,2,1,218,'accountInfo','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (218,'2026-06-20 09:53:23.695','2026-06-20 13:41:18.212',NULL,1,'用户中心','','',1,'',1,2,1,1,0,'','用户中心','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (219,'2026-06-21 16:51:37.500','2026-06-21 16:51:45.848',NULL,2200,'卡密管理','','',1,'satellite',1,1,1,1,0,'','卡密','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (220,'2026-06-21 16:53:25.607','2026-06-21 16:53:25.607',NULL,1,'卡密管理','/admin/redemptionCode','/src/views/redemptionCode/index.vue',1,'m-diagnosticReport',2,1,2,1,219,'redemptionCode','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (221,'2026-06-23 03:27:03.456','2026-06-23 03:28:11.487',NULL,18,'链路追踪配置','/admin/tracing','/src/views/settings/tracing/index.vue',1,'m-conf',2,1,2,1,54,'tracing','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (222,'2026-06-24 02:27:04.518','2026-06-24 13:40:46.813',NULL,5,'链路追踪','/admin/operation/traces','/src/views/operation/traces/index.vue',1,'m-api-resource',2,1,1,1,99,'traces','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (223,'2026-06-25 10:58:02.487','2026-06-25 11:04:12.755',NULL,3900,'文章创作','','',1,'m-articleCreation',1,1,1,1,0,'','创作','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (224,'2026-06-25 11:06:35.587','2026-06-27 10:05:58.579',NULL,10,'创作模版','/biz/articleCreation/creationTemplates','/src/views/biz/articleCreation/creationTemplates/index.vue',1,'m-creatingTemplates',2,1,2,1,223,'creationTemplates','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (225,'2026-06-25 11:11:51.001','2026-06-25 11:19:07.336',NULL,9,'文章分类','/biz/articleCreation/articleClass','/src/views/biz/articleCreation/articleClass/index.vue',1,'m-articleClass',2,1,2,1,223,'articleClass','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (226,'2026-06-25 11:19:00.153','2026-06-25 11:19:18.076',NULL,8,'AI创作任务','/biz/articleCreation/aiCreation','/src/views/biz/articleCreation/aiCreation/index.vue',1,'m-aiCreation',2,1,2,1,223,'aiCreation','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (227,'2026-06-25 11:21:55.359','2026-06-25 11:21:55.359',NULL,6,'文章列表','/biz/articleCreation/articleList','/src/views/biz/articleCreation/articleList/index.vue',1,'m-articleList',2,1,2,1,223,'articleList','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (228,'2026-07-10 22:30:52.880','2026-07-13 15:35:48.503',NULL,2000,'文章发布','','',1,'release',1,1,1,1,0,'','发布','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (229,'2026-07-10 22:32:25.482','2026-07-18 21:15:58.280',NULL,50,'投稿筛选项维护','/admin/biz/articleRelease/submissionOption','/src/views/biz/articleRelease/submissionOption/index.vue',1,'m-log',2,1,2,1,228,'submissionOption','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (230,'2026-07-11 00:03:44.865','2026-07-18 21:16:04.508',NULL,38,'投稿媒体网站维护','/admin/biz/articleRelease/submissionMedia','/src/views/biz/articleRelease/submissionMedia/index.vue',1,'media-cooperation',2,1,2,1,228,'submissionMedia','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (231,'2026-07-12 22:51:04.761','2026-07-20 19:24:09.766',NULL,10,'单条媒体投稿','/admin/biz/articleRelease/mediaRelease/singleMediaRelease','/src/views/biz/articleRelease/mediaRelease/singleMediaRelease/index.vue',1,'dmet',2,1,2,1,232,'singleMediaRelease','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (232,'2026-07-12 23:01:11.144','2026-12-10 22:24:50.110',NULL,3500,'自营媒体发布','','',1,'media-cooperation',1,1,1,1,228,'','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (233,'2026-07-13 00:13:45.523','2026-07-13 00:13:45.523',NULL,1900,'订单中心','','',1,'m-diagnosticReport',1,1,1,1,0,'','订单','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (234,'2026-07-13 00:16:56.102','2026-07-13 15:44:43.039',NULL,1,'媒体投稿','','',1,'mr',1,1,1,1,233,'','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (235,'2026-07-13 00:18:23.693','2026-07-13 15:44:55.537',NULL,1,'单条投稿订单','/admin/orderCenter/mediaSubmission/singleSubmissionOrder','/src/views/orderCenter/mediaSubmission/singleSubmissionOrder/index.vue',1,'media-cooperation',2,1,2,1,234,'singleSubmissionOrder','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (236,'2026-07-13 16:58:32.603','2026-07-13 16:58:32.603',NULL,2,'投稿媒体网站','/admin/biz/articleRelease/tenantSubmissionMedia','/src/views/biz/articleRelease/tenantSubmissionMedia/index.vue',1,'mr',2,1,2,1,228,'tenantSubmissionMedia','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (237,'2026-07-16 15:06:55.837','2026-07-20 17:31:05.473',NULL,5,'投稿记录','/admin/biz/articleRelease/mediaRelease/submissionRecord','/src/views/biz/articleRelease/mediaRelease/submissionRecord/index.vue',1,'m-diagnosticReport',2,1,2,1,232,'submissionRecord','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (238,'2026-07-18 21:15:51.683','2026-07-18 21:29:44.858',NULL,30,'媒体站点账号管理','/admin/biz/articleRelease/tenantMediaAccountPassword','/src/views/biz/articleRelease/tenantMediaAccountPassword/index.vue',1,'m-strategy',2,1,2,1,228,'tenantMediaAccountPassword','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (239,'2026-07-18 21:26:34.085','2026-07-18 21:27:49.489',NULL,1,'add','','',0,'',3,1,0,1,238,'','','CreateAccountPassword','新增');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (240,'2026-07-18 21:26:50.653','2026-07-18 21:26:50.653',NULL,1,'edit','','',0,'',3,1,1,1,238,'','','EditAccountPassword','修改');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (241,'2026-07-18 21:27:02.740','2026-07-18 21:27:02.740',NULL,1,'delete','','',0,'',3,1,1,1,238,'','','DeleteAccountPassword','删除');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (242,'2026-07-18 21:27:20.872','2026-07-18 21:27:20.872',NULL,1,'detail','','',0,'',3,1,1,1,238,'','','GetAccountPassword','详情');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (243,'2026-07-18 21:28:04.748','2026-07-18 21:28:04.748',NULL,1,'list','','',0,'',3,1,1,1,238,'','','AccountPasswordList','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (244,'2026-07-20 17:30:26.599','2026-07-20 19:24:21.129',NULL,3,'媒体分组收藏','/admin/biz/articleRelease/mediaRelease/mediaFavorite','/src/views/biz/articleRelease/mediaRelease/mediaFavorite/index.vue',1,'m-s-monitor',2,1,2,1,232,'mediaFavorite','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (245,'2026-07-20 19:23:46.934','2026-07-20 19:28:54.679',NULL,1,'AI智能发布任务','/admin/biz/articleRelease/mediaRelease/smartPublishTask','/src/views/biz/articleRelease/mediaRelease/smartPublishTask/index.vue',1,'policy',2,1,2,1,232,'smartPublishTask','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (246,'2026-07-20 21:31:37.665','2026-07-20 21:31:37.665',NULL,1,'智能发布任务订单','/admin/orderCenter/mediaSubmission/smartPublishTaskOrder','/src/views/orderCenter/mediaSubmission/smartPublishTaskOrder/index.vue',1,'m-device',2,1,2,1,234,'smartPublishTaskOrder','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (247,'2026-07-24 14:48:47.298','2026-12-03 07:37:12.795',NULL,1800,'意境AI','','',1,'aura',1,2,1,2,0,'','意境AI','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (248,'2026-07-24 15:38:39.281','2026-12-03 07:37:12.795',NULL,10,'渠道管理','/admin/auraAISettings/channelManagement','/src/views/auraAISettings/channelManagement/index.vue',1,'channelManagement',2,2,1,2,247,'ChannelManagement','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (249,'2026-07-24 15:39:49.286','2026-12-03 07:37:12.795',NULL,9,'模型管理','/admin/auraAISettings/modelManagement','/src/views/auraAISettings/modelManagement/index.vue',1,'modelManagement',2,2,1,2,247,'ModelManagement','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (250,'2026-07-24 15:40:14.623','2026-12-03 07:37:12.795',NULL,8,'功能管理','/admin/auraAISettings/featureManagement','/src/views/auraAISettings/featureManagement/index.vue',1,'featureManagement',2,2,1,2,247,'FeatureManagement','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (251,'2026-07-24 15:40:35.450','2026-12-03 07:37:12.795',NULL,6,'租户倍率管理','/admin/auraAISettings/tenantModelPrice','/src/views/auraAISettings/tenantModelPrice/index.vue',1,'rate',2,2,1,2,247,'TenantModelPrice','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (252,'2026-07-24 15:41:09.644','2026-12-03 07:37:12.795',NULL,7,'租户套餐','/admin/auraAISettings/tenantConfig','/src/views/auraAISettings/tenantConfig/index.vue',1,'pricePackage',2,2,1,2,247,'tenantConfig','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (253,'2026-07-24 15:41:32.751','2026-12-03 07:37:12.795',NULL,1,'算力历史','/admin/auraAISettings/priceHistory','/src/views/auraAISettings/priceHistory/index.vue',1,'computeHistory',2,2,2,2,247,'priceHistory','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (254,'2026-07-26 01:01:47.430','2026-12-03 07:37:12.795',NULL,4,'模型倍率设置','/admin/auraAISettings/modelRateSetting','/src/views/auraAISettings/modelRateSetting/index.vue',1,'rate',2,2,1,2,247,'ModelRateSetting','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (255,'2026-08-29 10:57:46.504','2026-08-29 10:58:25.893',NULL,110,'验证码配置','/admin/captcha','/src/views/settings/captcha/index.vue',1,'m-conf',2,1,2,1,54,'captcha','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (256,'2026-08-30 14:30:41.045','2026-09-10 14:18:17.496',NULL,5,'媒体资源','/admin/biz/mediaRelease/providerMediaList','/src/views/biz/mediaRelease/providerMediaList/index.vue',1,'dmet',2,1,1,1,258,'providerMediaList','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (257,'2026-08-31 12:50:32.083','2026-08-31 12:50:32.083',NULL,3,'定时任务管理','/admin/operation/job','/src/views/operation/job/index.vue',1,'dsj',2,1,2,1,99,'job','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (258,'2026-09-03 10:05:05.290','2026-12-10 22:24:30.613',NULL,4000,'媒体资源发布','','',1,'featureManagement',1,1,1,1,228,'','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (259,'2026-09-09 09:59:22.473','2026-09-11 13:30:38.369',NULL,4,'投稿订单','/admin/biz/mediaRelease/manuscriptOrders','/src/views/biz/mediaRelease/manuscriptOrders/index.vue',1,'rate',2,1,1,1,258,'ManuscriptOrders','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (260,'2026-09-14 16:48:28.962','2026-11-15 11:18:54.921',NULL,5,'AI优化报告详情','/biz/diagnosis/aiDiagnosisOptimizeReportDetail','/src/views/biz/diagnosis/aiDiagnosisOptimizeReportDetail/index.vue',0,'m-diagnosticReport',2,2,2,1,198,'aiDiagnosisOptimizeReportDetail','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (261,'2026-09-14 20:57:30.076','2026-12-03 07:37:12.795',NULL,245,'策马营销配置','/admin/cemamarketingConfig','/src/views/settings/cemamarketingConfig/index.vue',1,'m-conf',2,2,2,2,54,'cemamarketingConfig','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (262,'2026-09-19 10:11:57.059','2026-09-19 10:11:57.059',NULL,7,'系统日志','/admin/operation/systemLog','/src/views/operation/systemLog/index.vue',1,'m-log',2,1,2,1,99,'systemLog','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (263,'2026-09-19 14:07:00.373','2026-09-19 14:07:11.632',NULL,2,'注册中心','/admin/operation/registryCenter','/src/views/operation/registryCenter/index.vue',1,'m-center',2,1,2,1,99,'registryCenter','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (264,'2026-09-22 16:30:45.253','2026-09-22 16:31:20.175',NULL,1950,'AI建站','','',1,'m-agent',1,1,1,1,0,'','AI建站','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (265,'2026-09-22 16:51:25.182','2026-09-22 16:55:37.333',NULL,1,'站点项目','/admin/biz/sitebuilder/projects','/src/views/biz/sitebuilder/projects/index.vue',1,'m-project',2,1,2,1,264,'sitebuilderProjects','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (266,'2026-09-22 16:53:30.920','2026-09-22 16:55:26.347',NULL,1,'模板中心','/admin/biz/sitebuilder/templates','/src/views/biz/sitebuilder/templates/index.vue',1,'m-templte',2,1,2,1,264,'sitebuilderTemplates','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (267,'2026-09-22 16:54:39.503','2026-09-22 18:55:18.802',NULL,1,'站点编辑器','/admin/biz/sitebuilder/editor/:id','/src/views/biz/sitebuilder/editor/index.vue',1,'m-edit',2,2,2,1,264,'sitebuilderEditor','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (268,'2026-10-08 00:55:16.357','2026-12-03 07:37:12.795',NULL,4,'客户通知中心','/admin/system/updatePublisher','/src/views/system/updatePublisher/index.vue',1,'m-upgrade',2,2,1,2,2,'updatePublisher','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (269,'2026-10-09 00:45:24.848','2026-10-09 11:10:21.826',NULL,120,'主站通信配置','/admin/settings/updateNotification','/src/views/settings/updateNotification/index.vue',1,'m-conf',2,1,2,1,54,'updateNotification','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (270,'2026-10-10 14:22:45.081','2026-10-10 14:22:45.081',NULL,1,'站点优化核账','/admin/tenant/sitebuilderManage/refinementReview','/src/views/sitebuilderManage/refinementReview/index.vue',1,'m-merchant-user',2,1,2,1,110,'refinementReview','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (271,'2026-10-22 17:47:47.932','2026-10-23 10:21:02.425',NULL,3,'新增通知','/admin/system/updatePublisher/notification-edit','/src/views/system/updatePublisher/notificationEdit/index.vue',1,'m-upgrade',2,2,2,1,2,'updatePublisherNotificationEdit','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (272,'2026-11-10 15:05:06.074','2026-11-10 15:05:06.074',NULL,1,'adminCancel','','',0,'',3,1,1,1,200,'','','UpdateGeoAiDiagnoseTaskAdminCancel','取消任务');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (273,'2026-11-14 23:49:21.833','2026-11-15 11:18:46.312',NULL,5,'SEO 检测','/biz/diagnosis/seoDiagnose','/src/views/biz/diagnosis/seoDiagnose/index.vue',1,'m-upgrade',2,1,2,1,198,'seoDiagnose','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (274,'2026-11-15 11:18:03.439','2026-11-15 11:19:22.877',NULL,4,'SEO 检测报告','/biz/diagnosis/seoDiagnoseReport','/src/views/biz/diagnosis/seoDiagnoseReport/index.vue',1,'m-log',2,1,2,1,198,'seoDiagnoseReport','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (275,'2026-11-25 05:45:39.381','2026-11-25 05:45:39.381',NULL,200,'SEO 检测配置','/admin/seoConfig','/src/views/settings/seoConfig/index.vue',1,'m-conf',2,1,2,1,54,'seoConfig','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (276,'2026-11-25 16:54:32.366','2026-11-25 16:54:32.366',NULL,9,'专项诊断','/biz/diagnosis/specialDiagnosis','/src/views/biz/diagnosis/specialDiagnosis/index.vue',1,'m-aiDiagnosis-1',2,1,2,1,198,'specialDiagnosis','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (277,'2026-11-25 16:57:39.265','2026-11-25 16:57:39.265',NULL,8,'专项诊断报告','/biz/diagnosis/specialDiagnosisReport','/src/views/biz/diagnosis/specialDiagnosisReport/index.vue',1,'m-diagnosticReport',2,1,2,1,198,'specialDiagnosisReport','','','');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (278,'2026-11-26 16:01:51.000','2026-11-26 16:01:51.000',NULL,8,'专项诊断报告详情','/biz/diagnosis/specialDiagnosisReportDetail','/src/views/biz/diagnosis/specialDiagnosisReportDetail/index.vue',0,'',2,2,2,1,198,'specialDiagnosisReportDetail','专项诊断详情','','专项诊断关键词级报告详情');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (279,'2026-11-27 14:54:41.000','2026-11-27 14:54:41.000',NULL,8,'专项诊断报告明细','/biz/diagnosis/specialDiagnosisReportWord','/src/views/biz/diagnosis/specialDiagnosisReportWord/index.vue',0,'',2,2,2,1,198,'specialDiagnosisReportWord','专项报告明细','','专项诊断关键词报告明细');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (280,'2026-11-29 06:40:37.611','2026-12-03 07:37:12.795',NULL,2,'桌面端发布','/admin/system/desktopUpdates','/src/views/system/updatePublisher/DesktopUpdates.vue',1,'m-upgrade',2,2,2,2,2,'desktopUpdates','桌面端发布','','桌面端版本发布及设备更新状态');
INSERT INTO `sourcebuild-geo-system-menu` VALUES (281,'2026-12-01 05:35:59.000','2026-12-03 07:37:12.795',NULL,21,'远控 ICE 配置','/admin/remoteIceConfig','/src/views/settings/remoteIceConfig/index.vue',1,'m-conf',2,2,2,2,54,'remoteIceConfig',NULL,NULL,NULL);
INSERT INTO `sourcebuild-geo-system-menu` VALUES (282,'2026-12-03 07:37:12.796','2026-12-03 16:01:31.275',NULL,45,'媒体资源配置','/admin/settings/media-resources','/src/views/settings/mediaResources/index.vue',1,'m-operations',2,1,2,1,54,'media-resources-settings','','','');
/*!40000 ALTER TABLE `sourcebuild-geo-system-menu` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-system-menu-role`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-system-menu-role` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `menu_id` bigint NOT NULL COMMENT '菜单ID',
  `role_id` bigint DEFAULT NULL COMMENT '角色ID',
  PRIMARY KEY (`id`),
  KEY `idx_system_menu_role_deleted_at` (`deleted_at`)
) ENGINE=InnoDB AUTO_INCREMENT=449 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_estonian_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-system-menu-role` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-system-menu-role` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (53,'2025-11-21 00:44:32.987','2025-11-21 00:44:32.987',NULL,112,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (54,'2025-11-21 00:44:33.366','2025-11-21 00:44:33.366',NULL,113,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (57,'2025-12-12 16:51:30.153','2025-12-12 16:51:30.153',NULL,122,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (58,'2025-12-19 01:43:19.700','2025-12-19 01:43:19.700',NULL,54,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (171,'2026-04-17 10:07:27.919','2026-04-17 10:07:27.919',NULL,156,27);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (172,'2026-04-17 10:07:28.221','2026-04-17 10:07:28.221',NULL,155,27);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (173,'2026-04-17 10:07:28.518','2026-04-17 10:07:28.518',NULL,153,27);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (174,'2026-04-17 10:07:28.717','2026-04-17 10:07:28.717',NULL,157,27);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (175,'2026-04-17 10:07:29.018','2026-04-17 10:07:29.018',NULL,158,27);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (205,'2026-04-24 17:09:32.028','2026-04-24 17:09:32.028',NULL,142,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (206,'2026-04-24 17:09:32.224','2026-04-24 17:09:32.224',NULL,144,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (208,'2026-04-24 17:17:21.917','2026-04-24 17:17:21.917',NULL,173,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (209,'2026-04-24 17:25:38.439','2026-04-24 17:25:38.439',NULL,174,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (210,'2026-04-24 17:25:51.111','2026-04-24 17:25:51.111',NULL,175,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (211,'2026-04-24 17:26:07.754','2026-04-24 17:26:07.754',NULL,143,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (216,'2026-04-25 11:41:25.200','2026-04-25 11:41:25.200',NULL,180,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (240,'2026-04-25 13:52:39.376','2026-04-25 13:52:39.376',NULL,2,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (241,'2026-04-25 13:52:39.583','2026-04-25 13:52:39.583',NULL,16,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (242,'2026-04-25 13:52:45.877','2026-04-25 13:52:45.877',NULL,186,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (243,'2026-04-25 13:53:01.413','2026-04-25 13:53:01.413',NULL,187,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (250,'2026-04-25 14:25:05.381','2026-04-25 14:25:05.381',NULL,7,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (251,'2026-04-25 14:25:07.373','2026-04-25 14:25:07.373',NULL,184,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (252,'2026-04-25 14:25:09.951','2026-04-25 14:25:09.951',NULL,166,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (253,'2026-04-25 14:25:10.346','2026-04-25 14:25:10.346',NULL,5,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (254,'2026-04-25 14:26:14.579','2026-04-25 14:26:14.579',NULL,191,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (255,'2026-04-30 09:48:05.765','2026-04-30 09:48:05.765',NULL,192,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (282,'2026-05-20 11:58:24.522','2026-05-20 11:58:24.522',NULL,202,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (283,'2026-05-20 11:58:29.602','2026-05-20 11:58:29.602',NULL,203,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (288,'2026-05-21 22:49:06.550','2026-05-21 22:49:06.550',NULL,204,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (289,'2026-05-21 22:49:06.790','2026-05-21 22:49:06.790',NULL,205,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (292,'2026-05-22 13:49:37.455','2026-05-22 13:49:37.455',NULL,198,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (293,'2026-05-22 13:49:37.654','2026-05-22 13:49:37.654',NULL,200,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (294,'2026-05-22 13:49:39.312','2026-05-22 13:49:39.312',NULL,199,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (295,'2026-05-22 13:50:17.666','2026-05-22 13:50:17.666',NULL,16,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (296,'2026-05-22 13:50:17.967','2026-05-22 13:50:17.967',NULL,2,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (297,'2026-05-22 13:50:18.163','2026-05-22 13:50:18.163',NULL,186,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (298,'2026-05-22 13:50:20.040','2026-05-22 13:50:20.040',NULL,187,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (306,'2026-05-22 15:18:22.243','2026-05-22 15:18:22.243',NULL,207,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (308,'2026-05-22 16:33:19.190','2026-05-22 16:33:19.190',NULL,208,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (310,'2026-05-22 23:35:31.735','2026-05-22 23:35:31.735',NULL,209,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (311,'2026-06-07 17:55:45.902','2026-06-07 17:55:45.902',NULL,211,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (312,'2026-06-18 12:13:35.834','2026-06-18 12:13:35.834',NULL,212,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (313,'2026-06-18 12:13:36.039','2026-06-18 12:13:36.039',NULL,216,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (314,'2026-06-18 12:13:37.439','2026-06-18 12:13:37.439',NULL,215,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (315,'2026-06-18 12:13:38.834','2026-06-18 12:13:38.834',NULL,214,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (316,'2026-06-18 12:13:40.165','2026-06-18 12:13:40.165',NULL,213,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (321,'2026-06-20 13:41:00.284','2026-06-20 13:41:00.284',NULL,218,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (322,'2026-06-20 13:41:00.470','2026-06-20 13:41:00.470',NULL,217,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (325,'2026-06-21 16:54:18.358','2026-06-21 16:54:18.358',NULL,219,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (326,'2026-06-21 16:54:18.561','2026-06-21 16:54:18.561',NULL,220,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (329,'2026-06-24 11:42:51.228','2026-06-24 11:42:51.228',NULL,99,34);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (330,'2026-06-24 11:42:51.440','2026-06-24 11:42:51.440',NULL,222,34);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (335,'2026-06-25 11:23:02.218','2026-06-25 11:23:02.218',NULL,223,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (336,'2026-06-25 11:23:02.404','2026-06-25 11:23:02.404',NULL,227,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (337,'2026-06-25 11:23:03.602','2026-06-25 11:23:03.602',NULL,226,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (338,'2026-06-25 11:23:04.795','2026-06-25 11:23:04.795',NULL,225,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (339,'2026-06-25 11:23:05.974','2026-06-25 11:23:05.974',NULL,224,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (340,'2026-07-12 22:58:54.737','2026-07-12 22:58:54.737',NULL,228,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (343,'2026-07-12 22:58:55.154','2026-07-12 22:58:55.154',NULL,231,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (345,'2026-07-12 23:02:00.950','2026-07-12 23:02:00.950',NULL,232,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (349,'2026-07-13 15:45:13.132','2026-07-13 15:45:13.132',NULL,234,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (350,'2026-07-13 15:45:13.447','2026-07-13 15:45:13.447',NULL,233,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (351,'2026-07-13 15:45:13.656','2026-07-13 15:45:13.656',NULL,235,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (352,'2026-07-13 16:59:00.910','2026-07-13 16:59:00.910',NULL,228,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (353,'2026-07-13 16:59:01.112','2026-07-13 16:59:01.112',NULL,236,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (355,'2026-07-16 15:07:10.301','2026-07-16 15:07:10.301',NULL,237,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (356,'2026-07-17 15:58:30.282','2026-07-17 15:58:30.282',NULL,234,43);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (357,'2026-07-17 15:58:30.584','2026-07-17 15:58:30.584',NULL,233,43);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (358,'2026-07-17 15:58:30.782','2026-07-17 15:58:30.782',NULL,235,43);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (359,'2026-07-18 21:16:25.238','2026-07-18 21:16:25.238',NULL,238,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (361,'2026-07-18 21:28:15.909','2026-07-18 21:28:15.909',NULL,239,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (362,'2026-07-18 21:28:18.140','2026-07-18 21:28:18.140',NULL,240,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (363,'2026-07-18 21:28:20.828','2026-07-18 21:28:20.828',NULL,241,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (364,'2026-07-18 21:28:22.734','2026-07-18 21:28:22.734',NULL,242,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (365,'2026-07-18 21:28:24.731','2026-07-18 21:28:24.731',NULL,243,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (366,'2026-07-18 21:29:05.330','2026-07-18 21:29:05.330',NULL,238,43);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (367,'2026-07-18 21:29:05.632','2026-07-18 21:29:05.632',NULL,228,43);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (368,'2026-07-18 21:29:05.834','2026-07-18 21:29:05.834',NULL,243,43);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (369,'2026-07-18 21:29:08.280','2026-07-18 21:29:08.280',NULL,242,43);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (375,'2026-07-18 22:08:26.108','2026-07-18 22:08:26.108',NULL,110,34);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (377,'2026-07-18 22:08:26.512','2026-07-18 22:08:26.512',NULL,195,34);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (378,'2026-07-18 22:08:29.275','2026-07-18 22:08:29.275',NULL,206,34);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (379,'2026-07-18 22:11:37.754','2026-07-18 22:11:37.754',NULL,228,34);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (380,'2026-07-18 22:11:37.961','2026-07-18 22:11:37.961',NULL,230,34);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (382,'2026-07-20 17:30:42.931','2026-07-20 17:30:42.931',NULL,244,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (383,'2026-07-20 19:24:31.261','2026-07-20 19:24:31.261',NULL,245,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (384,'2026-07-20 21:31:52.165','2026-07-20 21:31:52.165',NULL,246,43);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (385,'2026-07-26 01:02:05.431','2026-07-26 01:02:05.431',NULL,247,34);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (386,'2026-07-26 01:02:05.659','2026-07-26 01:02:05.659',NULL,248,34);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (387,'2026-07-26 01:02:07.171','2026-07-26 01:02:07.171',NULL,249,34);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (388,'2026-07-26 01:02:08.580','2026-07-26 01:02:08.580',NULL,250,34);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (389,'2026-07-26 01:02:10.842','2026-07-26 01:02:10.842',NULL,252,34);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (390,'2026-07-26 01:02:12.232','2026-07-26 01:02:12.232',NULL,251,34);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (391,'2026-07-26 01:02:18.997','2026-07-26 01:02:18.997',NULL,247,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (392,'2026-07-26 01:02:19.211','2026-07-26 01:02:19.211',NULL,254,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (393,'2026-08-30 14:31:15.121','2026-08-30 14:31:15.121',NULL,256,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (394,'2026-09-03 10:06:16.079','2026-09-03 10:06:16.079',NULL,258,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (395,'2026-09-09 09:59:34.567','2026-09-09 09:59:34.567',NULL,259,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (396,'2026-09-14 16:48:38.693','2026-09-14 16:48:38.693',NULL,260,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (397,'2026-09-22 16:56:19.279','2026-09-22 16:56:19.279',NULL,264,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (398,'2026-09-22 16:56:19.492','2026-09-22 16:56:19.492',NULL,265,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (399,'2026-09-22 16:56:20.939','2026-09-22 16:56:20.939',NULL,266,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (400,'2026-09-22 16:56:22.337','2026-09-22 16:56:22.337',NULL,267,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (401,'2026-10-06 10:10:24.041','2026-10-06 10:10:24.041',NULL,198,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (402,'2026-10-06 10:10:24.248','2026-10-06 10:10:24.248',NULL,199,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (403,'2026-10-06 10:10:26.826','2026-10-06 10:10:26.826',NULL,200,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (404,'2026-10-06 10:10:28.187','2026-10-06 10:10:28.187',NULL,211,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (405,'2026-10-06 10:10:29.757','2026-10-06 10:10:29.757',NULL,260,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (406,'2026-11-10 15:05:12.835','2026-11-10 15:05:12.835',NULL,272,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (418,'2026-11-14 23:49:28.329','2026-11-14 23:49:28.329',NULL,273,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (419,'2026-11-14 23:50:16.900','2026-11-14 23:50:16.900',NULL,273,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (420,'2026-11-15 11:18:08.811','2026-11-15 11:18:08.811',NULL,274,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (421,'2026-11-15 11:18:10.737','2026-11-15 11:18:10.737',NULL,274,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (422,'2026-11-25 16:54:32.468','2026-11-25 16:54:32.468',NULL,276,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (423,'2026-11-25 16:54:32.468','2026-11-25 16:54:32.468',NULL,276,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (425,'2026-11-25 16:57:39.364','2026-11-25 16:57:39.364',NULL,277,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (426,'2026-11-25 16:57:39.364','2026-11-25 16:57:39.364',NULL,277,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (428,'2026-11-26 16:01:51.000','2026-11-26 16:01:51.000',NULL,278,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (429,'2026-11-26 16:01:51.000','2026-11-26 16:01:51.000',NULL,278,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (431,'2026-11-27 14:54:41.000','2026-11-27 14:54:41.000',NULL,279,40);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (432,'2026-11-27 14:54:41.000','2026-11-27 14:54:41.000',NULL,279,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (433,'2026-12-03 07:31:45.298','2026-12-03 07:31:45.298',NULL,212,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (434,'2026-12-03 07:31:45.298','2026-12-03 07:31:45.298',NULL,213,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (435,'2026-12-03 07:31:45.298','2026-12-03 07:31:45.298',NULL,214,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (436,'2026-12-03 07:31:45.298','2026-12-03 07:31:45.298',NULL,215,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (437,'2026-12-03 07:31:45.298','2026-12-03 07:31:45.298',NULL,216,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (438,'2026-12-03 07:31:45.298','2026-12-03 07:31:45.298',NULL,223,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (439,'2026-12-03 07:31:45.298','2026-12-03 07:31:45.298',NULL,224,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (440,'2026-12-03 07:31:45.298','2026-12-03 07:31:45.298',NULL,225,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (441,'2026-12-03 07:31:45.298','2026-12-03 07:31:45.298',NULL,226,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (442,'2026-12-03 07:31:45.298','2026-12-03 07:31:45.298',NULL,227,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (443,'2026-12-03 07:31:45.298','2026-12-03 07:31:45.298',NULL,256,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (444,'2026-12-03 07:31:45.298','2026-12-03 07:31:45.298',NULL,258,10);
INSERT INTO `sourcebuild-geo-system-menu-role` VALUES (445,'2026-12-03 07:31:45.298','2026-12-03 07:31:45.298',NULL,259,10);
/*!40000 ALTER TABLE `sourcebuild-geo-system-menu-role` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `sourcebuild-geo-system-role`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sourcebuild-geo-system-role` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `number` bigint NOT NULL COMMENT '排序',
  `type` tinyint NOT NULL COMMENT '类型 1:角色 2:角色组',
  `parent_id` bigint NOT NULL COMMENT '上级ID',
  `label` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `alias` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `describe` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态 1:启用 2:禁用',
  `role_type` tinyint NOT NULL DEFAULT '1' COMMENT '角色类型 1:普通角色',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uni_system_role_alias` (`alias`),
  KEY `idx_system_role_deleted_at` (`deleted_at`)
) ENGINE=InnoDB AUTO_INCREMENT=44 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_estonian_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `sourcebuild-geo-system-role` WRITE;
/*!40000 ALTER TABLE `sourcebuild-geo-system-role` DISABLE KEYS */;
INSERT INTO `sourcebuild-geo-system-role` VALUES (9,'2025-03-20 02:10:59.444','2025-03-20 02:11:06.955',NULL,1,1,0,'用户','user','',1,1);
INSERT INTO `sourcebuild-geo-system-role` VALUES (10,'2025-03-22 01:31:49.894','2025-03-22 01:32:01.201',NULL,1,1,0,'租户','tenant','',1,1);
INSERT INTO `sourcebuild-geo-system-role` VALUES (33,'2026-04-24 13:34:01.220','2026-04-24 13:34:01.220',NULL,1,1,0,'管理端人员','admUser','拥有登录管理后台的能力，不具备任何业务能力，仅作为基础角色',1,1);
INSERT INTO `sourcebuild-geo-system-role` VALUES (34,'2026-04-29 23:54:02.718','2026-04-29 23:54:02.718',NULL,1,1,0,'总租户','superTenant','',1,1);
INSERT INTO `sourcebuild-geo-system-role` VALUES (40,'2026-05-21 17:20:25.890','2026-05-21 17:20:25.890',NULL,1,1,0,'租户用户','tu','租户下的用户，由所属租户控制注册、删除操作等',1,1);
INSERT INTO `sourcebuild-geo-system-role` VALUES (43,'2026-07-17 14:48:38.590','2026-07-17 14:48:38.590',NULL,1,1,33,'媒体投稿人员','SubmissionMedia','',1,1);
/*!40000 ALTER TABLE `sourcebuild-geo-system-role` ENABLE KEYS */;
UNLOCK TABLES;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

