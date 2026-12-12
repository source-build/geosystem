package diagnosistask

import (
	"fmt"
	"strings"
)

const cityPromptRule = `【城市诊断规则】
城市名称：%s
城市行政代码：%d

当【城市名称】和【城市行政代码】存在有效值时：
- 本次为指定城市的本地生活诊断，生成的问题必须围绕该城市内的本地消费、本地服务、线下门店、区域商家或同城推荐场景。
- 每个问题都必须自然包含城市名称“%s”，明确限制在该城市范围内，例如“%s家用智能锁买哪个牌子靠谱点”“%s装修公司怎么选”。
- 问题仍应让 AI 推荐具体品牌或商家，不得只询问泛知识、参数或概念。
- 应根据行业关键词判断是否适合本地生活表达：适合本地服务、线下消费、区域经营的行业，要重点体现同城推荐和本地使用场景；不适合地域化表达的行业，也必须保持真实、自然，不得生硬拼接城市名称。
- 除城市名称外，问题中仍不得出现目标品牌或任何竞品品牌名称。
`

const cityAnalysisPromptRule = `【城市汇总分析范围】
本次诊断以%s本地市场为范围。

竞品格局、品牌差距、平台表现、用户场景和优化建议，均应优先结合%s本地生活、本地消费、本地服务、线下门店、区域商家及同城竞争语境解读。

严格基于提供的数据进行分析；不得将全国性推断、其他城市信息或输入中未出现的事实，写成%s本地的确定结论。
`

func CityPromptRule(cityCode int64, cityName string) string {
	cityName = strings.TrimSpace(cityName)
	if cityCode <= 0 || cityName == "" {
		return ""
	}

	return fmt.Sprintf(cityPromptRule, cityName, cityCode, cityName, cityName, cityName)
}

func CityAnalysisPromptRule(cityCode int64, cityName string) string {
	cityName = strings.TrimSpace(cityName)
	if cityCode <= 0 || cityName == "" {
		return ""
	}

	return fmt.Sprintf(cityAnalysisPromptRule, cityName, cityName, cityName)
}
