<template>
  <div
    ref="pageRef"
    class="page-sw"
    v-loading="loading"
    @scroll.passive="updateActiveSection"
  >
    <div
      v-if="detail && word"
      ref="reportRef"
      class="rd diagnosis-report-detail"
    >
      <section id="report-overview" class="card report-section overview">
        <div class="overview-top">
          <button type="button" class="back" data-pdf-exclude @click="goBack"
            ><ArrowLeft :size="14" />返回列表</button
          >
          <span class="status-label" :data-state="word.status"
            ><i aria-hidden="true"></i
            >{{
              word.report_progress?.platform
                ? "平台分析中"
                : wordStatuses[word.status] || "关键词报告"
            }}</span
          >
          <div class="overview-actions" data-pdf-exclude>
            <el-button
              class="refresh-button"
              text
              :loading="loading"
              @click="load()"
              >刷新</el-button
            >
            <el-button
              class="refresh-button"
              text
              :icon="FileDown"
              :loading="exporting"
              :disabled="loading"
              @click="exportPdf"
              >导出 PDF</el-button
            >
          </div>
        </div>

        <p v-if="word.status === 'failed'" class="report-failure"
          >失败原因：{{ word.failure_reason || "暂无记录" }}</p
        >
        <div v-if="word.report_progress" class="report-stage">
          <span role="status">{{
            reportProgressLabel(word.report_progress)
          }}</span>
          <el-progress
            :percentage="reportProgressPercent(word.report_progress)"
            :stroke-width="6"
            aria-label="报告生成进度"
          />
        </div>

        <div class="hero-heading">
          <div class="hero-info">
            <div class="overview-title">
              <span class="report-kind">专项诊断 / 关键词报告</span>
              <h1>{{ word.keyword }}</h1>
            </div>
            <div class="hero-tags">
              <span v-if="word.brand" class="overview-brand"
                ><Building2 :size="14" aria-hidden="true" /><span
                  >目标品牌 <strong>{{ word.brand }}</strong></span
                ></span
              >
              <span
                v-if="word.status === 'done' && word.updated_at"
                class="overview-time"
                ><Clock :size="13" aria-hidden="true" />报告生成于
                {{ formatDate(word.updated_at) }}</span
              >
            </div>
          </div>
          <div class="hero-context">
            <div v-if="analyzedPlatforms.length" class="hero-platforms">
              <span class="platforms-label">参与分析</span>
              <span
                v-for="platform in analyzedPlatforms"
                :key="platform"
                class="platform-logo"
                :title="platformLabel(platform)"
              >
                <img
                  v-if="platformIcons[platform]"
                  :src="platformIcons[platform]"
                  :alt="platformLabel(platform)"
                />
              </span>
            </div>
            <span v-if="failedPlatforms.length" class="coverage-warning"
              >{{
                failedPlatforms.length
              }}
              个平台未取得有效回答，未参与统计</span
            >
          </div>
        </div>

        <template v-if="report">
          <div class="overview-conclusion">
            <div class="conclusion-copy">
              <span class="conclusion-label">本次诊断结论</span>
              <h2>
                <template v-for="(part, index) in conclusionParts" :key="index">
                  <span v-if="part.platform" class="gap-platform"
                    ><img
                      v-if="platformIcons[part.platform]"
                      :src="platformIcons[part.platform]"
                      alt=""
                    />{{ part.text }}</span
                  >
                  <template v-else>{{ part.text }}</template>
                </template>
              </h2>
              <div class="result-brief" aria-label="样本覆盖与品牌提及">
                <span
                  >已分析
                  <strong class="brief-coverage">{{
                    report.metrics.analyzed_platforms
                  }}</strong>
                  个平台</span
                >
                <span>
                  <strong class="brief-mentioned">{{
                    report.metrics.mentioned
                  }}</strong>
                  个平台提及目标品牌
                  <span
                    v-if="mentioningPlatforms.length"
                    class="mentioning-platforms"
                  >
                    <span
                      v-for="platform in mentioningPlatforms"
                      :key="platform"
                      class="gap-platform"
                    >
                      <img
                        v-if="platformIcons[platform]"
                        :src="platformIcons[platform]"
                        alt=""
                      />{{ platformLabel(platform) }}
                    </span>
                  </span>
                </span>
                <span
                  v-if="
                    report.version >= 2 && report.metrics.recommended != null
                  "
                >
                  <strong class="brief-recommended">{{
                    report.metrics.recommended
                  }}</strong>
                  个平台明确推荐
                </span>
              </div>
              <div v-if="platformGaps.length" class="conclusion-gaps">
                <h3>平台差异</h3>
                <ul class="conclusion-findings">
                  <li v-for="(gap, index) in platformGaps" :key="index">
                    <template v-for="(part, partIndex) in gap" :key="partIndex">
                      <span v-if="part.platform" class="gap-platform"
                        ><img
                          v-if="platformIcons[part.platform]"
                          :src="platformIcons[part.platform]"
                          alt=""
                        />{{ part.text }}</span
                      >
                      <template v-else>{{ part.text }}</template>
                    </template>
                  </li>
                </ul>
              </div>
              <div
                v-if="sampleLimits.length || hasUncountedSearchResults"
                class="overview-limits"
              >
                <h3>样本限制</h3>
                <p v-if="hasUncountedSearchResults" class="citation-note">
                  <strong
                    >{{ searchResultPlatformCount }} 个平台留有搜索结果</strong
                  >，本报告暂未匹配到引用来源。
                </p>
                <ul v-if="sampleLimits.length">
                  <li v-for="(limit, index) in sampleLimits" :key="index">
                    <template
                      v-for="(part, partIndex) in limit"
                      :key="partIndex"
                    >
                      <span v-if="part.platform" class="gap-platform">{{
                        part.text
                      }}</span>
                      <template v-else>{{ part.text }}</template>
                    </template>
                  </li>
                </ul>
              </div>
            </div>
          </div>

          <div class="metrics" aria-label="核心诊断指标">
            <div class="metric metric--blue">
              <Gauge :size="18" class="metric-icon" />
              <span class="metric-label">品牌提及率</span>
              <strong
                >{{ formatMetric(report.metrics.mention_rate)
                }}<small
                  v-if="metricNumber(report.metrics.mention_rate) !== undefined"
                  >%</small
                ></strong
              >
              <small
                >{{ report.metrics.mentioned }} /
                {{ report.metrics.analyzed_platforms }} 个平台提及</small
              >
            </div>
            <div class="metric metric--teal">
              <MessageSquareQuote :size="18" class="metric-icon" />
              <span class="metric-label">有效分析覆盖</span>
              <strong
                >{{ report.metrics.analyzed_platforms
                }}<small v-if="detail.answers.length">
                  / {{ detail.answers.length }}</small
                ></strong
              >
              <small>{{
                detail.answers.length
                  ? "已分析平台 / 计划采集平台"
                  : "已分析平台数"
              }}</small>
            </div>
            <div class="metric metric--orange">
              <Trophy :size="18" class="metric-icon" />
              <span class="metric-label">首位推荐</span>
              <strong
                >{{ report.metrics.first_position }}<small> 个</small></strong
              >
              <small>品牌排在回答第 1 位</small>
            </div>
            <div class="metric metric--purple">
              <Users :size="18" class="metric-icon" />
              <span class="metric-label">竞品品牌</span>
              <strong>{{
                report.version >= 2 && report.competitor_summary
                  ? report.competitor_summary.length
                  : "—"
              }}</strong>
              <small>出现在平台回答中</small>
            </div>
          </div>

          <details class="more-metrics" open>
            <summary>查看推荐位置、引用等更多指标</summary>
            <div class="mini-metrics">
              <div class="mini mini--blue"
                ><span>前三推荐</span
                ><strong v-if="report.version >= 2"
                  >{{ report.metrics.top_three }} 个</strong
                ><strong v-else>—</strong></div
              >
              <div class="mini mini--teal"
                ><span>明确推荐</span
                ><strong v-if="report.version >= 2"
                  >{{ report.metrics.recommended }} 个</strong
                ><strong v-else>—</strong></div
              >
              <div class="mini mini--orange"
                ><span>平均推荐位置</span
                ><strong>{{
                  formatMetric(report.metrics.average_position)
                }}</strong></div
              >
              <div class="mini mini--orange"
                ><span>可核对排名</span
                ><strong v-if="report.version >= 2"
                  >{{ report.metrics.ranked_platforms }} 个</strong
                ><strong v-else>—</strong></div
              >
              <div class="mini mini--rose"
                ><span>已提取引用</span
                ><strong>{{ report.metrics.citations }} 条</strong></div
              >
              <div v-if="report.version >= 3" class="mini mini--teal"
                ><span>我方官网标注</span
                ><strong
                  >{{ report.metrics.target_official_platforms }} 个</strong
                ></div
              >
              <div v-if="report.version >= 3" class="mini mini--rose"
                ><span>竞品官网标注</span
                ><strong
                  >{{ report.metrics.competitor_official_platforms }} 个</strong
                ></div
              >
              <div v-if="report.version >= 3" class="mini mini--purple"
                ><span>竞品替代</span
                ><strong
                  >{{ report.metrics.alternative_platforms }} 个</strong
                ></div
              >
            </div>

            <div v-if="findingTags.length" class="tags metric-findings">
              <span
                v-for="item in findingTags"
                :key="item.kind"
                class="tag"
                :class="findingTagClass(item.kind)"
                >{{ item.label }} × {{ item.count }}</span
              >
            </div>
          </details>

          <div v-if="report.comparison" class="comparison-strip">
            <span class="comparison-title"
              ><Repeat :size="13" />同词复测 · 对比任务 #{{
                report.comparison.task_id
              }}</span
            >
            <span :class="comparisonChip(report.comparison.mention_rate_change)"
              >提及率
              {{ formatMetricDelta(report.comparison.mention_rate_change, 1) }}
              个百分点</span
            >
            <span :class="comparisonChip(report.comparison.recommended_change)"
              >明确推荐
              {{ formatMetricDelta(report.comparison.recommended_change) }}
              个平台</span
            >
            <span
              :class="comparisonChip(report.comparison.target_official_change)"
              >我方官网归属
              {{ formatMetricDelta(report.comparison.target_official_change) }}
              个平台</span
            >
            <span :class="comparisonChip(report.comparison.alternative_change)"
              >竞品替代
              {{ formatMetricDelta(report.comparison.alternative_change) }}
              个平台</span
            >
          </div>
        </template>
        <p v-else-if="legacyReport" class="raw-answer">{{ legacyReport }}</p>
        <p v-else class="empty-message">{{
          word.status === "closed"
            ? "报告已结束，仍可查看已采集的原始回答。"
            : word.report_progress?.platform
              ? "平台分析中"
              : wordStatuses[word.status]
        }}</p>
      </section>

      <section
        v-if="report?.platforms?.length || detail.answers.length"
        id="platform-performance"
        class="card report-section"
      >
        <div class="section-heading">
          <h2><MonitorSmartphone :size="16" />平台表现</h2>
          <span class="muted"
            >{{ analyzedPlatforms.length }} 个平台有分析结果<span
              v-if="failedPlatforms.length"
            >
              · {{ failedPlatforms.length }} 个未取得回答</span
            >
            · 选择平台卡片可查看依据</span
          >
        </div>
        <PlatformPerformance
          :analyses="report?.platforms ?? []"
          :answers="detail.answers"
          :finding-labels="findingLabels"
          :capture-statuses="captureStatuses"
          :source-summaries="sourceSummaries"
          @open-answer="openRawAnswer"
          @open-sources="openPlatformSources"
        />
      </section>

      <section
        v-if="sourceGroups.length"
        id="report-sources"
        class="card report-section"
      >
        <div class="section-heading">
          <h2><Link2 :size="16" />引用与搜索来源</h2>
          <span class="muted">{{ sourceGroups.length }} 个平台</span>
        </div>
        <component
          v-for="group in sourceGroups"
          :is="group.sources.length || group.named.length ? 'details' : 'div'"
          :key="group.platform"
          class="report-evidence source-group"
          :id="`report-source-${group.platform}`"
          :open="sourceGroups.length === 1 ? true : undefined"
        >
          <component
            :is="group.sources.length || group.named.length ? 'summary' : 'div'"
            class="source-group-heading"
          >
            <span class="evidence-platform-name"
              ><span
                v-if="platformIcons[group.platform]"
                class="source-platform-icon"
                ><img :src="platformIcons[group.platform]" alt="" /></span
              >{{ platformLabel(group.platform) }}</span
            >
            <span
              class="source-group-meta"
              :class="{ 'source-group-meta--missing': group.note }"
              >{{ group.summary }}</span
            >
          </component>
          <p v-if="group.note && group.named.length" class="section-explain">{{
            group.note
          }}</p>
          <ul
            v-if="group.sources.length || group.named.length"
            class="source-links"
          >
            <li
              v-for="source in [...group.sources, ...group.named]"
              :key="
                source.url || JSON.stringify([source.title, source.evidence])
              "
            >
              <div class="source-row">
                <span class="source-status-slot">
                  <span
                    class="source-status"
                    :data-kind="
                      source.matched
                        ? 'matched'
                        : source.url
                          ? 'search'
                          : 'missing'
                    "
                  >
                    {{
                      source.matched
                        ? "已关联到回答"
                        : source.url
                          ? "联网搜索结果"
                          : "未提供链接"
                    }}
                  </span>
                </span>
                <div class="source-text">
                  <a
                    v-if="source.url"
                    :href="source.url"
                    target="_blank"
                    rel="noopener noreferrer"
                  >
                    {{ source.title }}
                    <ArrowUpRight :size="11" aria-hidden="true" />
                  </a>
                  <strong v-else>{{ source.title }}</strong>
                  <span v-if="source.domain" class="source-domain">{{
                    source.domain
                  }}</span>
                  <p
                    v-if="source.subject || source.role"
                    class="source-context"
                    >{{
                      [sourceRoles[source.role ?? ""], source.subject]
                        .filter(Boolean)
                        .join("：")
                    }}</p
                  >
                  <blockquote
                    v-if="source.evidence"
                    class="source-context source-quote"
                  >
                    <span class="source-quote-label">回答原文片段</span>
                    {{ source.evidence }}
                  </blockquote>
                </div>
              </div>
            </li>
          </ul>
        </component>
      </section>

      <section
        v-if="competitorFindings.length || report?.competitor_summary?.length"
        id="competitor-coverage"
        class="card report-section"
      >
        <div class="section-heading">
          <h2><Users :size="15" />竞品与选择依据</h2>
          <span v-if="competitorFindings.length" class="muted"
            >{{ competitorFindings.length }} 条有原文依据的发现</span
          >
        </div>
        <ul v-if="competitorFindings.length" class="competitor-findings">
          <li v-for="(item, index) in competitorFindings" :key="index">
            <div class="competitor-finding-head">
              <strong>{{ item.subject }}</strong>
              <span
                v-for="platform in [
                  ...new Set(item.evidence.map((entry) => entry.platform)),
                ]"
                :key="platform"
                class="platform"
              >
                <img
                  v-if="platformIcons[platform]"
                  :src="platformIcons[platform]"
                  alt=""
                />{{ platformLabel(platform) }}
              </span>
            </div>
            <p class="finding-text">
              <template
                v-for="(part, partIndex) in splitPlatformGap(item.finding)"
                :key="partIndex"
              >
                <span v-if="part.platform" class="gap-platform"
                  ><img
                    v-if="platformIcons[part.platform]"
                    :src="platformIcons[part.platform]"
                    alt=""
                  />{{ part.text }}</span
                >
                <template v-else>{{ part.text }}</template>
              </template>
            </p>
            <details class="report-evidence">
              <summary class="evidence-summary"
                >查看 {{ item.evidence.length }} 条原文依据</summary
              >
              <blockquote v-for="(entry, i) in item.evidence" :key="i">
                <b class="evidence-platform-name"
                  ><img
                    v-if="platformIcons[entry.platform]"
                    :src="platformIcons[entry.platform]"
                    alt=""
                  />{{ platformLabel(entry.platform) }}</b
                >
                <ReportAnswerMarkdown
                  :content="cleanAiAnswerMarkup(entry.excerpt)"
                  class="evidence-markdown"
                />
              </blockquote>
            </details>
          </li>
        </ul>
        <p v-else class="muted competitor-no-reason"
          >本次报告记录了出现的竞品。可核对的推荐理由暂无。</p
        >
        <details
          v-if="report?.competitor_summary?.length"
          class="report-evidence competitor-coverage"
        >
          <summary
            >查看
            {{ report.competitor_summary.length }} 个竞品的提及平台</summary
          >
          <div class="competitor-rows">
            <div
              v-for="competitor in [...report.competitor_summary].sort(
                (a, b) => b.platforms.length - a.platforms.length,
              )"
              :key="competitor.name"
              class="competitor-row"
            >
              <strong>{{ competitor.name }}</strong>
              <div class="tags">
                <span
                  v-for="platform in competitor.platforms"
                  :key="platform"
                  class="platform platform-chip"
                >
                  <img
                    v-if="platformIcons[platform]"
                    :src="platformIcons[platform]"
                    alt=""
                  />{{ platformLabel(platform) }}
                </span>
              </div>
              <span class="count-chip"
                >{{ competitor.platforms.length }} 平台</span
              >
              <a
                class="competitor-search"
                data-pdf-exclude
                :href="bingSearchUrl(competitor.name)"
                target="_blank"
                rel="noopener noreferrer"
                :aria-label="`在 Bing 搜索 ${competitor.name}`"
                :title="`在 Bing 搜索 ${competitor.name}`"
              >
                <Search :size="13" aria-hidden="true" />搜索
              </a>
            </div>
          </div>
        </details>
      </section>

      <section
        v-for="group in crossSections"
        :id="group.key"
        :key="group.key"
        class="card report-section cross-section"
      >
        <div class="section-heading">
          <h2><component :is="group.icon" :size="15" />{{ group.title }}</h2>
          <span class="muted">{{ group.items.length }} 条发现</span>
        </div>
        <p class="section-explain">{{ group.explain }}</p>
        <ul class="cross-findings">
          <li v-for="(item, index) in group.items" :key="index">
            <div class="cross-finding-head">
              <strong>{{
                group.key === "source_insights"
                  ? formatPlatformNames(item.subject)
                  : item.subject
              }}</strong>
              <span
                v-for="platform in [
                  ...new Set(item.evidence.map((entry) => entry.platform)),
                ]"
                :key="platform"
                class="platform"
              >
                <img
                  v-if="platformIcons[platform]"
                  :src="platformIcons[platform]"
                  alt=""
                />{{ platformLabel(platform) }}
              </span>
            </div>
            <p class="finding-text">
              <template
                v-for="(part, partIndex) in splitPlatformGap(item.finding)"
                :key="partIndex"
              >
                <span v-if="part.platform" class="gap-platform"
                  ><img
                    v-if="platformIcons[part.platform]"
                    :src="platformIcons[part.platform]"
                    alt=""
                  />{{ part.text }}</span
                >
                <template v-else>{{ part.text }}</template>
              </template>
            </p>
            <details class="report-evidence">
              <summary class="evidence-summary"
                >查看 {{ item.evidence.length }} 条原文依据</summary
              >
              <div
                v-for="(evidence, evidenceIndex) in item.evidence"
                :key="evidenceIndex"
                class="cross-evidence-row"
              >
                <div class="cross-evidence-heading">
                  <b class="evidence-platform-name"
                    ><img
                      v-if="platformIcons[evidence.platform]"
                      :src="platformIcons[evidence.platform]"
                      alt=""
                    />{{ platformLabel(evidence.platform) }}</b
                  >
                  <template v-if="!evidenceSources(evidence).length">
                    <span class="evidence-link-missing">暂无匹配链接</span>
                    <a
                      v-if="sourceSummaries.has(evidence.platform)"
                      class="source-jump"
                      :href="'#report-source-' + evidence.platform"
                      @click.prevent="openPlatformSources(evidence.platform)"
                    >
                      <Link2 :size="11" aria-hidden="true" /><span
                        >查看平台来源</span
                      >
                    </a>
                  </template>
                </div>
                <div class="cross-evidence-content">
                  <ReportAnswerMarkdown
                    :content="cleanAiAnswerMarkup(evidence.excerpt)"
                    class="evidence-markdown"
                  />
                  <ul
                    v-if="evidenceSources(evidence).length"
                    class="source-links"
                    aria-label="原文关联链接"
                  >
                    <li
                      v-for="source in evidenceSources(evidence)"
                      :key="source.url"
                    >
                      <a
                        :href="source.url"
                        target="_blank"
                        rel="noopener noreferrer"
                      >
                        {{ source.title }}
                        <span class="evidence-link-tail"
                          ><ArrowUpRight :size="11" aria-hidden="true" /><span
                            v-if="source.domain"
                            class="source-domain"
                            >{{ source.domain }}</span
                          ></span
                        >
                      </a>
                    </li>
                  </ul>
                </div>
              </div>
            </details>
          </li>
        </ul>
      </section>

      <section
        v-if="report?.summary.research_points?.length"
        id="research-points"
        class="card report-section"
      >
        <div class="section-heading">
          <h2><FileSearch :size="15" />优先核查</h2>
          <span class="muted"
            >{{ report.summary.research_points.length }} 条</span
          >
        </div>
        <p class="section-explain"
          >找出 AI 对你品牌的哪些说法值得先核实。比如 AI
          给出的报价区间，可以对照官方报价，确认金额和适用条件。如果发现有误，就知道
          GEO 优化时该澄清哪条品牌信息，复测时也能检查 AI 的回答有没有纠正。</p
        >
        <ol class="research-list">
          <li
            v-for="(item, index) in report.summary.research_points"
            :key="index"
          >
            <div class="research-heading">
              <strong>{{ item.issue }}</strong>
              <span class="platform"
                ><img
                  v-if="platformIcons[item.platform]"
                  :src="platformIcons[item.platform]"
                  alt=""
                />{{ platformLabel(item.platform) }}</span
              >
            </div>
            <div class="research-direction">
              <b>核查方向</b>
              <p>{{ item.direction }}</p>
            </div>
            <details v-if="item.evidence" class="report-evidence">
              <summary class="evidence-summary">查看原文依据</summary>
              <blockquote>{{ item.evidence }}</blockquote>
            </details>
          </li>
        </ol>
      </section>

      <section id="raw-answers" class="card report-section">
        <div class="section-heading">
          <h2><MessagesSquare :size="15" />平台原始回答</h2>
          <span class="muted">{{ detail.answers.length }} 条采集记录</span>
        </div>
        <div class="answer-list">
          <details
            v-for="answer in detail.answers"
            :id="`raw-answer-${answer.id}`"
            :key="answer.id"
            class="answer-item"
            :class="{
              'answer-item--failed': [
                'failed',
                'timeout',
                'unavailable',
              ].includes(answer.status),
            }"
          >
            <summary>
              <span class="platform"
                ><img
                  v-if="platformIcons[answer.platform]"
                  :src="platformIcons[answer.platform]"
                  alt=""
                />{{ platformLabel(answer.platform) }}</span
              >
              <span
                class="answer-status"
                :data-tone="answerTone(answer.status)"
                >{{ captureStatuses[answer.status] || answer.status }}</span
              >
            </summary>
            <ReportAnswerMarkdown
              v-if="answer.answer?.output?.content"
              :content="cleanAiAnswerMarkup(answer.answer.output.content)"
            />
            <pre v-else-if="answer.answer" class="raw-json">{{
              JSON.stringify(answer.answer, null, 2)
            }}</pre>
            <p v-else class="empty-message">暂无回答内容</p>
          </details>
        </div>
      </section>

      <ReportFloatingNav
        :sections="navSections"
        :active-section="activeSection"
        @navigate="navigate"
      />
    </div>

    <div v-else-if="!loading" class="load-empty">
      <h2>{{ loadError || "暂无报告数据" }}</h2>
      <p>可以重新加载，或返回诊断记录列表。</p>
      <el-button type="primary" @click="load">重新加载</el-button
      ><el-button @click="goBack">返回</el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import {
  computed,
  nextTick,
  onBeforeUnmount,
  ref,
  shallowRef,
  watch,
} from "vue";
import { useRoute } from "vue-router";
import { ElMessage } from "element-plus";
import dayjs from "dayjs";
import type { FunctionalComponent } from "vue";
import {
  ArrowLeft,
  ArrowUpRight,
  Building2,
  Clock,
  FileDown,
  FileSearch,
  Gauge,
  MessageSquareQuote,
  MessagesSquare,
  MonitorSmartphone,
  Repeat,
  Search,
  Eye,
  Link2,
  Puzzle,
  TriangleAlert,
  Users,
} from "lucide-vue-next";
import { goBack } from "@/utils/route";
import {
  formatMetric,
  formatMetricDelta,
  metricNumber,
} from "../specialDiagnosisReportDetail/reportMetrics";
import {
  getSpecialTask,
  getSpecialWord,
  type SpecialCrossPlatformFinding,
  type SpecialTask,
  type SpecialWordDetail,
} from "@/api/biz/specialDiagnosis";
import {
  reportProgressLabel,
  reportProgressPercent,
} from "../specialDiagnosisReportDetail/reportProgress";
import {
  cleanAiAnswerMarkup,
  platformIcons,
  platformNames,
} from "../aiDiagnosisReportDetail/components/reportData";
import PlatformPerformance from "./PlatformPerformance.vue";
import { collectReportSources, sourcesForEvidence } from "./reportSources";
import ReportAnswerMarkdown from "../aiDiagnosisReportDetail/components/ReportAnswerMarkdown.vue";
import ReportFloatingNav from "../aiDiagnosisReportDetail/components/ReportFloatingNav.vue";
import { openReportPrintPreview } from "../aiDiagnosisReportDetail/components/ReportPrintPreview";
import "../aiDiagnosisReportDetail/components/report-shared.scss";

defineOptions({ name: "specialDiagnosisReportWord" });

const route = useRoute();
const taskId = computed(() => {
  const value = Number(route.query.task);
  return Number.isSafeInteger(value) && value > 0 ? value : null;
});
const wordId = computed(() => {
  const value = Number(route.query.word);
  return Number.isSafeInteger(value) && value > 0 ? value : null;
});

const loading = ref(false);
const exporting = ref(false);
const loadError = ref("");
const detail = shallowRef<SpecialWordDetail | null>(null);
const task = shallowRef<SpecialTask | null>(null);
const pageRef = ref<HTMLElement>();
const reportRef = ref<HTMLElement>();
const activeSection = ref("report-overview");

const word = computed(() => detail.value?.word);
const report = computed(() => detail.value?.report ?? null);
const sourceGroups = computed(() =>
  collectReportSources(
    detail.value?.answers ?? [],
    report.value?.platforms ?? [],
  ),
);
const sourceSummaries = computed(
  () =>
    new Map(
      sourceGroups.value.map((group) => [
        group.platform,
        { text: group.summary, missingLinks: Boolean(group.note) },
      ]),
    ),
);
const sourceRoles: Record<string, string> = {
  target_official: "回答标注为目标品牌官网",
  competitor_official: "回答标注为竞品官网",
  third_party: "来源于外部资料",
};
const sourcesByPlatform = computed(
  () =>
    new Map(sourceGroups.value.map((group) => [group.platform, group.sources])),
);
const evidenceSources = (evidence: { platform: string; excerpt: string }) =>
  sourcesForEvidence(
    evidence.excerpt,
    sourcesByPlatform.value.get(evidence.platform) ?? [],
  );

const legacyReport = computed(() => detail.value?.legacy_report ?? "");
const analyzedPlatforms = computed(
  () => report.value?.platforms?.map((item) => item.platform) ?? [],
);
const mentioningPlatforms = computed(
  () =>
    report.value?.platforms
      ?.filter((item) => item.mentioned === true)
      .map((item) => item.platform) ?? [],
);
const searchResultPlatformCount = computed(
  () =>
    (detail.value?.answers ?? []).filter((answer) => {
      const results = answer.answer?.output?.searchResults;
      return (
        answer.status === "done" && Array.isArray(results) && results.length > 0
      );
    }).length,
);
const hasUncountedSearchResults = computed(
  () =>
    searchResultPlatformCount.value > 0 &&
    metricNumber(report.value?.metrics.citations) === 0,
);
const failedPlatforms = computed(() =>
  (detail.value?.answers ?? []).filter((answer) =>
    ["failed", "timeout", "unavailable"].includes(answer.status),
  ),
);

const wordStatuses: Record<string, string> = {
  collecting: "采集中",
  pending: "报告待处理",
  running: "生成报告中",
  done: "报告已生成",
  failed: "失败 · 未生成报告",
  closed: "已结束",
};
const captureStatuses: Record<string, string> = {
  waiting: "待安排",
  queued: "排队中",
  running: "采集中",
  done: "已采集",
  failed: "采集失败",
  timeout: "排队超时",
  unavailable: "无在线设备",
};
const findingLabels: Record<string, string> = {
  strength: "推荐理由",
  limitation: "限制与风险",
  comparison: "竞品对比",
  specification: "参数与主张",
  price: "原文报价",
  decision_factor: "选择因素",
  verification: "核验线索",
  inclusion: "入围理由",
  exclusion: "排除理由",
  alternative: "竞品替代",
  decision_gap: "决策证据缺口",
};
const crossIcons: Record<string, FunctionalComponent> = {
  brand_visibility: Eye,
  source_insights: Link2,
  decision_gaps: Puzzle,
  conflicts: TriangleAlert,
};
const crossGroups = [
  {
    key: "brand_visibility",
    title: "品牌是否进入推荐名单",
    explain:
      "查看哪些 AI 平台在回答这个关键词时把你的品牌列为候选或明确推荐，以及它们给出的理由。",
  },
  {
    key: "source_insights",
    title: "AI 参考资料的差异",
    explain:
      "看看不同 AI 平台回答同一个问题时提到了哪些资料。展开原文依据可查看回答摘录，有匹配链接时也可打开出处。",
  },
  {
    key: "decision_gaps",
    title: "缺少的关键证据 · 看 AI 做推荐还需要哪些资料",
    explain:
      "AI 推荐时想找但没找到的关键信息（官网、案例、评测等）。补上这些内容，有机会改变平台的推荐判断。",
  },
  {
    key: "conflicts",
    title: "各平台说法矛盾之处 · 看哪些信息需要先核实",
    explain:
      "比如豆包说支持私有化部署，DeepSeek 说只提供云端版本。展开原文，先确认两边说的是不是同一个版本或套餐，再查官方说明，弄清实际支持哪些部署方式，避免选错方案。",
  },
] as const;

const platformLabel = (value: string) => platformNames[value] ?? value;
const bingSearchUrl = (brand: string) =>
  `https://www.bing.com/search?q=${encodeURIComponent(brand)}`;
const platformGapNames = new Map<string, string>();
for (const [code, name] of Object.entries(platformNames)) {
  platformGapNames.set(code, code);
  platformGapNames.set(name.toLowerCase(), code);
}
const escapePattern = (value: string) =>
  value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
const gapNamePatterns = [...platformGapNames.keys()]
  .sort((a, b) => b.length - a.length)
  .map((name) =>
    /^\w+$/.test(name) ? `\\b${escapePattern(name)}\\b` : escapePattern(name),
  );
const gapPlatformPattern = new RegExp(gapNamePatterns.join("|"), "gi");

function splitPlatformGap(text: string) {
  const parts: Array<{ text: string; platform?: string }> = [];
  let end = 0;
  for (const match of text.matchAll(gapPlatformPattern)) {
    const start = match.index ?? 0;
    if (start > end) parts.push({ text: text.slice(end, start) });
    const platform = platformGapNames.get(match[0].toLowerCase());
    parts.push({
      text: platform ? platformLabel(platform) : match[0],
      platform,
    });
    end = start + match[0].length;
  }
  if (end < text.length) parts.push({ text: text.slice(end) });
  return parts;
}
const formatPlatformNames = (text: string) =>
  splitPlatformGap(text)
    .map((part) => part.text)
    .join("");
const conclusionParts = computed(() =>
  splitPlatformGap(report.value?.summary.conclusion ?? ""),
);
const platformGaps = computed(() =>
  (report.value?.summary.platform_gaps ?? []).map(splitPlatformGap),
);
const sampleLimits = computed(() =>
  (report.value?.summary.sample_limits ?? [])
    .filter((text) => text.trim())
    .map(splitPlatformGap),
);
const formatDate = (date: string) =>
  date ? dayjs(date).format("YYYY-MM-DD HH:mm") : "—";

const findingTagClass = (kind: string) => {
  if (["strength", "inclusion"].includes(kind)) return "tag--success";
  if (["limitation", "exclusion", "alternative"].includes(kind))
    return "tag--danger";
  if (["price", "verification"].includes(kind)) return "tag--warning";
  return "tag--primary";
};
const comparisonChip = (value: number) => {
  const rounded = Number(metricNumber(value)?.toFixed(1) ?? 0);
  return rounded > 0
    ? "chip chip--up"
    : rounded < 0
      ? "chip chip--down"
      : "chip chip--flat";
};
const answerTone = (status: string) => {
  if (status === "done") return "done";
  if (["failed", "timeout", "unavailable"].includes(status)) return "failed";
  return "busy";
};

const findingTags = computed(() =>
  Object.entries(findingLabels)
    .map(([kind, label]) => ({
      kind,
      label,
      count: report.value?.metrics.finding_counts?.[kind] ?? 0,
    }))
    .filter((item) => item.count > 0),
);
const competitorFindings = computed<SpecialCrossPlatformFinding[]>(() => {
  if (!report.value) return [];
  const findings = (report.value.summary.competitor_insights ?? [])
    .map((item) => ({
      ...item,
      evidence: (item.evidence ?? []).filter(
        (entry) => entry.platform && entry.excerpt?.trim(),
      ),
    }))
    .filter(
      (item) =>
        item.subject?.trim() && item.finding?.trim() && item.evidence.length,
    );
  if (findings.length) return findings;

  return (report.value.platforms ?? []).flatMap((platform) => {
    const competitors = new Set(
      (platform.competitors ?? []).map((name) => name.trim()),
    );
    return (platform.findings ?? [])
      .filter(
        (item) =>
          [
            "strength",
            "inclusion",
            "comparison",
            "alternative",
            "decision_factor",
          ].includes(item.kind) &&
          competitors.has(item.subject?.trim()) &&
          item.detail?.trim() &&
          item.evidence?.trim(),
      )
      .map((item) => ({
        subject: item.subject,
        finding: item.detail,
        evidence: [{ platform: platform.platform, excerpt: item.evidence }],
      }));
  });
});

const crossSections = computed(() =>
  report.value
    ? crossGroups
        .map((group) => ({
          ...group,
          icon: crossIcons[group.key],
          items: report.value?.summary[group.key] ?? [],
        }))
        .filter((group) => group.items.length > 0)
    : [],
);

const crossNavLabels: Record<string, string> = {
  brand_visibility: "推荐名单",
  source_insights: "参考资料",
  decision_gaps: "证据缺口",
  conflicts: "说法矛盾",
};
const navCandidates = computed(() => [
  { id: "report-overview", label: "概览", enabled: true },
  {
    id: "platform-performance",
    label: "平台表现",
    enabled: !!(
      report.value?.platforms?.length || detail.value?.answers.length
    ),
  },
  {
    id: "report-sources",
    label: "引用来源",
    enabled: sourceGroups.value.length > 0,
  },
  {
    id: "competitor-coverage",
    label: "竞品依据",
    enabled: !!(
      competitorFindings.value.length ||
      report.value?.competitor_summary?.length
    ),
  },
  ...crossSections.value.map((group) => ({
    id: group.key,
    label: crossNavLabels[group.key] ?? group.title.slice(0, 4),
    enabled: true,
  })),
  {
    id: "research-points",
    label: "待核查",
    enabled: !!report.value?.summary.research_points?.length,
  },
  {
    id: "raw-answers",
    label: "原始回答",
    enabled: !!detail.value?.answers.length,
  },
]);
const navSections = computed(() =>
  navCandidates.value.filter((section) => section.enabled),
);

let request = 0;
let stopped = false;
let timer: ReturnType<typeof setTimeout> | undefined;

async function exportPdf() {
  const element = reportRef.value;
  const currentWord = word.value;
  if (!element || !currentWord || loading.value || exporting.value) return;
  const name =
    (currentWord.brand || currentWord.keyword)
      .replace(/[\\/:*?"<>|]/g, "")
      .trim() || "关键词";
  const date = dayjs(task.value?.created_at).format("YYYYMMDD");
  exporting.value = true;
  try {
    await openReportPrintPreview(
      element,
      `${name}-专项诊断报告-${date}.pdf`,
      "special",
    );
  } catch (error) {
    ElMessage.error(
      error instanceof Error
        ? error.message
        : "打开 PDF 打印预览失败，请稍后重试",
    );
  } finally {
    exporting.value = false;
  }
}

async function load(quiet = false) {
  const id = taskId.value;
  const wid = wordId.value;
  if (id === null || wid === null) {
    loadError.value = "任务或关键词 ID 无效";
    return;
  }
  const current = ++request;
  if (!quiet) loading.value = true;
  try {
    const [wordResponse, taskResponse] = await Promise.all([
      getSpecialWord(id, wid),
      task.value ? Promise.resolve(null) : getSpecialTask(id),
    ]);
    if (wordResponse.data.code !== 0) throw wordResponse.data;
    if (taskResponse && taskResponse.data.code !== 0) throw taskResponse.data;
    if (current !== request || stopped) return;
    detail.value = wordResponse.data.result;
    if (taskResponse) task.value = taskResponse.data.result.task;
    loadError.value = "";
  } catch (error: any) {
    if (!quiet && current === request && !stopped)
      loadError.value = error?.err_msg || "关键词报告加载失败";
  } finally {
    if (current === request) loading.value = false;
  }
}

function openPlatformSources(platform: string) {
  const id = `report-source-${platform}`;
  const section = reportRef.value?.querySelector(`#${CSS.escape(id)}`);
  if (section instanceof HTMLDetailsElement) section.open = true;
  void navigate(id);
}

async function navigate(id: string) {
  const container = pageRef.value;
  const section = reportRef.value?.querySelector<HTMLElement>(
    `#${CSS.escape(id)}`,
  );
  if (!container || !section) return;
  container.scrollTo({
    top:
      container.scrollTop +
      section.getBoundingClientRect().top -
      container.getBoundingClientRect().top -
      16,
    behavior: window.matchMedia("(prefers-reduced-motion: reduce)").matches
      ? "auto"
      : "smooth",
  });
}

function openRawAnswer(id: number) {
  const answer = reportRef.value?.querySelector<HTMLDetailsElement>(
    `#raw-answer-${id}`,
  );
  if (!answer) return;
  answer.open = true;
  answer.querySelector("summary")?.focus({ preventScroll: true });
  void navigate(answer.id);
}

function updateActiveSection() {
  const container = pageRef.value;
  if (!container) return;
  let active = "report-overview";
  for (const section of navSections.value) {
    const element = reportRef.value?.querySelector<HTMLElement>(
      `#${section.id}`,
    );
    if (
      element &&
      element.getBoundingClientRect().top -
        container.getBoundingClientRect().top <=
        100
    )
      active = section.id;
  }
  activeSection.value = active;
}

async function refresh() {
  if (stopped) return;
  const status = detail.value?.word.status;
  if (
    !loading.value &&
    ["collecting", "pending", "running"].includes(status ?? "")
  ) {
    await load(true);
    await nextTick();
  }
  if (!stopped) timer = setTimeout(refresh, 5000);
}

watch(
  [taskId, wordId],
  () => {
    ++request;
    detail.value = null;
    task.value = null;
    loadError.value = "";
    loading.value = false;
    void load();
  },
  { immediate: true },
);

timer = setTimeout(refresh, 5000);
onBeforeUnmount(() => {
  stopped = true;
  clearTimeout(timer);
});
</script>

<style scoped lang="scss">
.page-sw {
  height: 100%;
  overflow-y: auto;
  background: transparent;
}
.rd {
  width: 100%;
  box-sizing: border-box;
  padding: 16px 20px 36px;
}
.load-empty {
  text-align: center;
  padding: 100px 20px;
  color: var(--el-text-color-secondary);
  h2 {
    font-size: 18px;
  }
  p {
    font-size: 13px;
    margin: 16px 0 24px;
  }
}

.section-heading h2 {
  gap: 7px;
  svg {
    color: var(--section-accent, var(--report-blue));
  }
  &::before {
    content: "";
    flex: none;
    width: 3px;
    height: 14px;
    border-radius: 2px;
    background: var(--section-accent, var(--report-blue));
  }
}
#platform-performance {
  --section-accent: var(--report-cyan);
}
#brand-visibility,
#research-points {
  --section-accent: var(--report-purple);
}
#competitor-insights,
#competitor-coverage,
#conflicts {
  --section-accent: var(--report-rose);
}
#source-insights {
  --section-accent: var(--report-amber);
}
#decision-gaps {
  --section-accent: var(--report-blue);
}

.overview {
  --overview-primary-fill: #0054d8;
  --report-teal-ink: #008027;
  --report-teal-soft: #eefbf0;
  color: var(--report-text);
}
:global(html.dark #report-overview.overview) {
  --report-surface: #151e2f;
  --report-surface-subtle: #1c283c;
  --report-line: #2b3951;
  --report-text: #eef3ff;
  --report-body: #d2dcef;
  --report-muted: #a6b6ce;
  --report-blue: #8cbaff;
  --report-blue-soft: #1a3156;
  --report-teal-soft: #183525;
  --report-teal-ink: #60e88a;
  --report-amber-soft: #382c1c;
  --report-amber-ink: #ffc47b;
  --report-purple-soft: #2d2445;
  --report-purple-ink: #cab0ff;
  --report-rose-soft: #3f2535;
  --report-rose-ink: #ffa5bd;
}
.overview-top {
  display: flex;
  align-items: center;
  gap: 14px;
  padding-bottom: 14px;
  border-bottom: 1px solid var(--report-line);
}
.back {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 0;
  border: 0;
  background: none;
  color: var(--report-body);
  cursor: pointer;
  font-size: 12px;
  &:hover {
    color: var(--report-blue);
  }
}
.status-label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 10px;
  border-radius: 999px;
  background: var(--report-blue-soft);
  color: var(--report-blue);
  font-size: 12px;
  font-weight: 600;
  i {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: currentColor;
  }
  &[data-state="done"] {
    background: var(--el-color-success-light-9);
    color: var(--el-color-success);
  }
  &[data-state="failed"] {
    background: var(--report-rose-soft);
    color: var(--report-rose-ink);
  }
  &[data-state="closed"] {
    background: var(--report-surface-subtle);
    color: var(--report-muted);
  }
}
.report-failure {
  margin: 12px 0 0;
  color: var(--report-rose-ink);
  font-size: 13px;
}
.report-stage {
  display: grid;
  gap: 6px;
  width: min(100%, 320px);
  margin-top: 12px;
  color: var(--report-blue);
  font-size: 12px;
}
.overview-actions {
  display: flex;
  align-items: center;
  margin-inline-start: auto;
}
.refresh-button {
  border: 0;
  box-shadow: none;
  background: transparent;
  color: var(--report-blue);
  height: 32px;
  padding: 0 4px;
  &:hover,
  &:focus {
    background: transparent;
    color: var(--report-blue);
  }
}
.hero-heading {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 16px 20px;
  padding: 20px 0 12px;
}
.hero-info {
  flex: 1 1 320px;
  min-width: 0;
}
.overview-title {
  display: grid;
  gap: 5px;
  margin-bottom: 10px;
  h1 {
    margin: 0;
    color: var(--report-text);
    font-size: 24px;
    font-weight: 650;
    line-height: 1.35;
    overflow-wrap: anywhere;
  }
  .report-kind {
    color: var(--report-blue);
    font-size: 12px;
    font-weight: 600;
  }
}
.hero-tags {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px 12px;
  font-size: 12px;
  svg {
    flex: none;
  }
}
.overview-brand,
.overview-time {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-width: 0;
}
.overview-brand {
  padding: 4px 8px;
  border-radius: 6px;
  color: var(--report-purple-ink);
  background: var(--report-purple-soft);
  overflow-wrap: anywhere;
}
.overview-time {
  color: var(--report-muted);
}
.hero-context {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 8px;
}
.hero-platforms {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 7px;
  .platforms-label {
    color: var(--report-body);
    font-size: 12px;
    margin-right: 4px;
  }
}
.platform-logo {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 27px;
  height: 27px;
  background: #fff;
  border: 1px solid var(--report-line);
  border-radius: 7px;
  img {
    width: 17px;
    height: 17px;
    object-fit: contain;
  }
}
.coverage-warning {
  color: var(--report-amber-ink);
  font-size: 12px;
}
.overview-conclusion {
  margin-top: 4px;
  padding: 12px 0 0;
  border-top: 1px solid var(--report-line);
  overflow-wrap: anywhere;
  .conclusion-label {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    color: var(--report-purple-ink);
    font-size: 11px;
    font-weight: 600;
    &::before {
      content: "";
      width: 5px;
      height: 5px;
      flex: none;
      border-radius: 50%;
      background: var(--report-purple);
    }
  }
  h2 {
    display: block;
    margin: 6px 0;
    color: var(--report-text);
    font-size: 15px;
    font-weight: 600;
    line-height: 1.65;
  }
  .result-brief {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 4px 18px;
    margin: 0;
    color: var(--report-body);
    font-size: 13px;
    line-height: 1.75;
  }
  .mentioning-platforms {
    display: inline-flex;
    flex-wrap: wrap;
    gap: 3px 6px;
    margin-inline-start: 6px;
    color: var(--report-purple-ink);
    font-weight: 600;
  }
  .brief-coverage {
    color: var(--report-blue);
  }
  .brief-mentioned {
    color: var(--report-purple-ink);
  }
  .brief-recommended {
    color: var(--report-teal-ink);
  }
  .conclusion-gaps {
    margin-top: 10px;
    h3 {
      margin: 0 0 2px;
      color: var(--report-purple-ink);
      font-size: 12px;
    }
  }
  .conclusion-findings {
    margin: 0;
    padding-inline-start: 17px;
    color: var(--report-body);
    font-size: 12px;
    line-height: 1.75;
  }
  .overview-limits {
    display: grid;
    gap: 5px;
    margin-top: 12px;
    padding: 8px 12px;
    border-radius: 5px;
    background: var(--report-amber-soft);
    color: var(--report-body);
    font-size: 12px;
    line-height: 1.65;
    h3,
    p {
      margin: 0;
    }
    h3,
    .citation-note strong {
      color: var(--report-amber-ink);
    }
    h3 {
      font-size: 12px;
    }
    ul {
      display: grid;
      gap: 3px;
      margin: 0;
      padding-inline-start: 17px;
    }
    li::marker {
      color: var(--report-amber-ink);
    }
    .gap-platform {
      font-weight: 600;
    }
  }
}

.metrics {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
  margin-top: 16px;
}
.metric {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 6px;
  min-width: 0;
  padding: 12px 14px;
  border-radius: 8px;
  background: var(--metric-surface);
  strong {
    color: var(--metric-accent);
    font-size: 26px;
    line-height: 1.15;
    font-weight: 650;
    small {
      font-size: 13px;
      font-weight: 500;
      margin-inline-start: 2px;
    }
  }
  > small {
    color: var(--report-body);
    font-size: 12px;
    font-weight: 400;
  }
}
.metric-label {
  padding-inline-end: 20px;
  color: var(--metric-accent);
  font-size: 12px;
  font-weight: 600;
}
.metric-icon {
  position: absolute;
  top: 12px;
  right: 14px;
  width: 16px;
  height: 16px;
  color: var(--metric-accent);
  opacity: 0.72;
}
.metric--blue {
  --metric-accent: #fff;
  --metric-surface: var(--overview-primary-fill);
  > small {
    color: #f0f5ff;
  }
}
.metric--teal {
  --metric-accent: var(--report-teal-ink);
  --metric-surface: var(--report-teal-soft);
}
.metric--orange {
  --metric-accent: var(--report-amber-ink);
  --metric-surface: var(--report-amber-soft);
}
.metric--purple {
  --metric-accent: var(--report-purple-ink);
  --metric-surface: var(--report-purple-soft);
}

.mini-metrics {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  gap: 10px;
  margin-top: 10px;
}
.mini {
  display: grid;
  gap: 2px;
  padding: 11px 14px;
  border-radius: 9px;
  background: var(--mini-bg);
  span {
    color: var(--mini-ink);
    font-size: 12px;
  }
  strong {
    color: var(--mini-ink);
    font-size: 19px;
    font-weight: 650;
    line-height: 1.2;
    font-variant-numeric: tabular-nums;
  }
}
.mini--blue {
  --mini-bg: var(--report-blue-soft);
  --mini-ink: var(--report-blue);
}
.mini--teal {
  --mini-bg: var(--report-teal-soft);
  --mini-ink: var(--report-teal-ink);
}
.mini--orange {
  --mini-bg: var(--report-amber-soft);
  --mini-ink: var(--report-amber-ink);
}
.mini--rose {
  --mini-bg: var(--report-rose-soft);
  --mini-ink: var(--report-rose-ink);
}
.mini--purple {
  --mini-bg: var(--report-purple-soft);
  --mini-ink: var(--report-purple-ink);
}
.metric-findings {
  margin-top: 12px;
}
.more-metrics {
  margin-top: 12px;
}
.more-metrics summary {
  color: var(--report-blue);
  font-size: 13px;
  cursor: pointer;
}

.comparison-strip {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 10px;
  margin-top: 14px;
  .comparison-title {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    color: var(--report-body);
    font-size: 12px;
    font-weight: 600;
    svg {
      color: var(--report-purple);
    }
  }
  .chip {
    display: inline-flex;
    align-items: center;
    padding: 3px 10px;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
  }
  .chip--up {
    background: var(--report-teal-soft);
    color: var(--report-teal-ink);
  }
  .chip--down {
    background: var(--report-rose-soft);
    color: var(--report-rose-ink);
  }
  .chip--flat {
    background: var(--report-surface-subtle);
    color: var(--report-muted);
  }
}

.cross-findings {
  display: grid;
  gap: 0;
  margin: 0;
  padding: 0;
  list-style: none;
  li {
    display: grid;
    gap: 4px;
    padding: 12px 2px;
    border-bottom: 1px solid var(--report-line);
  }
  li:last-child {
    border-bottom: 0;
    padding-bottom: 0;
  }
  li:first-child {
    padding-top: 0;
  }
  p {
    margin: 0;
    color: var(--report-body);
    font-size: 13px;
    line-height: 1.65;
  }
  .report-evidence blockquote {
    background: linear-gradient(
      90deg,
      rgba(71, 85, 105, 0.12) 0%,
      rgba(71, 85, 105, 0.04) 32px,
      transparent 80px
    );
  }
}
.cross-finding-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 12px;
  font-size: 14px;
}
.section-explain {
  margin: -6px 0 10px;
  color: var(--report-muted);
  font-size: 12px;
  line-height: 1.7;
}
#research-points > .section-explain {
  margin-block-end: 18px;
}
.cross-finding-head strong {
  color: var(--report-blue);
}
.cross-finding-head .platform {
  padding: 2px 7px;
  border: 1px solid var(--report-line);
  border-radius: 5px;
  font-size: 12px;
  white-space: nowrap;
}
.cross-finding-head .platform img {
  width: 14px;
  height: 14px;
}

.result-brief {
  margin: 4px 0 8px;
  color: var(--report-body);
  font-size: 14px;
  line-height: 1.65;
}
.result-brief strong {
  color: var(--report-blue);
  font-variant-numeric: tabular-nums;
}
.competitor-findings {
  display: grid;
  gap: 0;
  margin: 0;
  padding: 0;
  list-style: none;
}
.competitor-findings > li,
.research-list > li {
  padding: 12px 2px;
  border-bottom: 1px solid var(--report-line);
}
.competitor-findings > li:last-child,
.research-list > li:last-child {
  border-bottom: 0;
  padding-bottom: 0;
}
.competitor-findings > li:first-child,
.research-list > li:first-child {
  padding-top: 0;
}
.competitor-finding-head,
.research-heading {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 12px;
  font-size: 14px;
}
.competitor-finding-head strong {
  color: var(--report-rose-ink);
}
.competitor-finding-head .platform {
  font-size: 12px;
}
.competitor-finding-head .platform img {
  width: 14px;
  height: 14px;
}
.competitor-findings p {
  margin: 6px 0;
  color: var(--report-body);
  font-size: 13px;
  line-height: 1.65;
}
.competitor-coverage .competitor-rows {
  margin-top: 8px;
}
.competitor-no-reason {
  margin: 4px 0;
}
.competitor-search {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  padding: 2px 9px;
  border-radius: 999px;
  border: 1px solid var(--report-line);
  color: var(--report-blue);
  font-size: 11px;
  font-weight: 600;
  white-space: nowrap;
  text-decoration: none;
  transition:
    border-color 0.16s ease,
    background-color 0.16s ease;
}
.competitor-search:hover {
  border-color: var(--report-blue);
  background: var(--report-blue-soft);
}
.report-evidence {
  margin-top: 6px;
}
.report-evidence summary {
  cursor: pointer;
  color: var(--report-blue);
  font-size: 12px;
}
.report-evidence blockquote {
  margin: 4px 0 0;
  padding: 5px 12px 5px 13px;
  border-radius: 6px;
  background: linear-gradient(
    90deg,
    rgba(242, 104, 129, 0.12) 0%,
    rgba(242, 104, 129, 0.04) 32px,
    transparent 80px
  );
  color: var(--report-body);
  font-size: 13px;
  line-height: 1.6;
  overflow-wrap: anywhere;
  b {
    display: inline-block;
    margin-inline-end: 6px;
    flex: none;
  }
}
.evidence-markdown {
  display: block;
}
.report-evidence blockquote .evidence-markdown {
  margin-top: 0;
}
.evidence-markdown :deep(.md-editor) {
  padding: 0;
}
.evidence-markdown :deep(.md-editor-preview-wrapper) {
  padding: 0;
  margin: 0;
}
.evidence-markdown :deep(.md-editor-preview) {
  font-size: 13px;
  line-height: 1.6;
  color: var(--report-body);
}
.evidence-markdown :deep(.md-editor-preview p) {
  margin: 2px 0;
}
.evidence-markdown :deep(.md-editor-preview li) {
  margin: 2px 0;
}
.report-evidence blockquote b.evidence-platform-name {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.evidence-platform-name img {
  display: inline-block;
  width: 13px;
  height: 13px;
  flex: none;
  object-fit: contain;
  vertical-align: middle;
}

.gap-platform {
  display: inline-block;
  white-space: nowrap;
  img {
    display: inline-block;
    width: 12px;
    height: 12px;
    margin-inline: 2px 3px;
    object-fit: contain;
    vertical-align: -2px;
  }
}
.overview-conclusion .gap-platform {
  font-weight: 600;
}

.competitor-rows {
  display: grid;
  gap: 8px;
}
.competitor-row {
  display: grid;
  grid-template-columns: minmax(120px, auto) minmax(0, 1fr) auto auto;
  align-items: center;
  gap: 8px 16px;
  padding: 10px 14px;
  border: 1px solid var(--report-line);
  border-radius: 9px;
  background: var(--report-surface);
  strong {
    color: var(--report-rose-ink);
    font-size: 13px;
  }
  .count-chip {
    display: inline-flex;
    align-items: center;
    padding: 2px 9px;
    border-radius: 999px;
    background: var(--report-rose-soft);
    color: var(--report-rose-ink);
    font-size: 11px;
    font-weight: 600;
    white-space: nowrap;
  }
}
.platform-chip {
  padding: 3px 9px;
  border-radius: 6px;
  background: var(--report-surface-subtle);
  border: 1px solid var(--report-line);
  font-size: 11px;
}

.research-list {
  display: grid;
  gap: 0;
  margin: 0;
  padding: 0;
  list-style: none;

  > li {
    display: grid;
    gap: 7px;
    padding: 12px 0;
    border-block-end: 1px solid
      color-mix(in srgb, var(--report-line) 70%, transparent);
  }
  .research-heading {
    gap: 4px 8px;
    font-size: 13px;
    line-height: 1.5;
  }
  .platform {
    gap: 4px;
    padding: 1px 6px;
    border: 1px solid var(--report-line);
    border-radius: 5px;
    font-size: 11px;
    white-space: nowrap;
  }
  .platform img {
    width: 13px;
    height: 13px;
  }
  .report-evidence {
    margin: 0;
  }
  blockquote {
    margin: 5px 0 0;
    padding: 0 8px;
    border-inline-start: 2px solid var(--report-line);
    border-radius: 0;
    background: none;
    font-size: 12px;
    line-height: 1.6;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
}
.research-direction {
  display: grid;
  grid-template-columns: max-content minmax(0, 1fr);
  gap: 8px;
  color: var(--report-body);
  font-size: 12px;
  line-height: 1.6;
}
.research-direction b {
  color: var(--report-purple);
}
.research-direction p {
  margin: 0;
  overflow-wrap: anywhere;
}

.answer-list {
  display: grid;
  gap: 8px;
}
.answer-item {
  padding: 10px 14px;
  border: 1px solid var(--report-line);
  border-radius: 9px;
  background: var(--report-surface);
  summary {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 8px;
    list-style: none;
    cursor: pointer;
    &::-webkit-details-marker {
      display: none;
    }
  }
  .answer-status {
    padding: 2px 9px;
    border-radius: 999px;
    background: var(--report-blue-soft);
    color: var(--report-blue);
    font-size: 11px;
    font-weight: 600;
    &[data-tone="done"] {
      background: var(--report-teal-soft);
      color: var(--report-teal-ink);
    }
    &[data-tone="failed"] {
      background: var(--report-rose-soft);
      color: var(--report-rose-ink);
    }
  }
  &.answer-item--failed {
    border-color: var(--report-rose-soft);
  }
}
.raw-json {
  margin: 8px 0 0;
  padding: 10px 12px;
  border-radius: 6px;
  background: var(--report-surface-subtle);
  font-size: 12px;
  line-height: 1.6;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

@media (max-width: 1000px) {
  .metrics {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (max-width: 900px) {
  .hero-context {
    align-items: flex-start;
  }
  .competitor-row {
    grid-template-columns: minmax(0, 1fr) auto;
    .tags {
      grid-column: 1 / -1;
    }
  }
}
@media (max-width: 650px) {
  .rd {
    padding: 12px 12px 32px;
  }
  .metrics {
    grid-template-columns: minmax(0, 1fr);
  }
  .metric {
    padding: 14px;
  }
}

#report-sources .section-heading {
  margin-bottom: 6px;
}
.source-group {
  margin-top: 0;
}
.source-group + .source-group {
  border-block-start: 1px solid
    color-mix(in srgb, var(--el-border-color-lighter) 45%, transparent);
}
.source-group-heading {
  display: grid;
  grid-template-columns: 10px 94px minmax(0, 1fr);
  align-items: center;
  gap: 4px 12px;
  padding: 8px 4px;
  font-size: 12px;
  line-height: 1.5;
}
.source-group-heading::-webkit-details-marker {
  display: none;
}
.source-group-heading .evidence-platform-name {
  grid-column: 2;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--el-text-color-primary);
  font-weight: 600;
}
.source-platform-icon {
  display: inline-grid;
  place-items: center;
  box-sizing: border-box;
  flex: none;
  width: 23px;
  height: 23px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 5px;
}
.source-platform-icon img {
  width: 16px;
  height: 16px;
}
.source-group-meta {
  grid-column: 3;
  color: var(--report-muted);
}
.source-group-meta--missing {
  color: var(--el-color-danger);
}
summary.source-group-heading::before {
  content: "";
  grid-area: 1 / 1;
  justify-self: center;
  width: 6px;
  height: 6px;
  background: currentColor;
  clip-path: polygon(12% 0, 100% 50%, 12% 100%);
  transition: transform 160ms ease;
}
.source-group[open] > summary.source-group-heading::before {
  transform: rotate(90deg);
}
.source-group[open] > .source-links,
.source-group[open] > .section-explain,
.answer-item[open] > :not(summary),
.report-evidence[open] > .cross-evidence-row {
  animation: source-group-enter 180ms ease-out both;
}
@keyframes source-group-enter {
  from {
    opacity: 0;
    transform: translateY(4px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}
@media (prefers-reduced-motion: reduce) {
  summary.source-group-heading::before {
    transition: none;
  }
  .source-group[open] > .source-links,
  .source-group[open] > .section-explain,
  .answer-item[open] > :not(summary),
  .report-evidence[open] > .cross-evidence-row {
    animation: none;
  }
}
.source-group .section-explain {
  margin: 3px 0;
}
.source-group .source-links {
  gap: 6px;
  margin: 2px 0 9px;
  padding-inline-start: 14px;
}
.source-row {
  display: grid;
  grid-template-columns: 76px minmax(0, 1fr);
  align-items: baseline;
  gap: 8px;
  font-size: 12px;
  line-height: 1.5;
}
.source-text {
  min-width: 0;
}
.source-row .source-text > a,
.source-row .source-text > strong,
.source-row .source-text > .source-domain {
  display: inline;
}
.source-row .source-text > a svg {
  display: inline-block;
}
.source-row .source-domain {
  font-size: 11px;
}
.source-status {
  display: inline-block;
  padding: 1px 5px;
  border-radius: 4px;
  font-size: 10px;
  font-weight: 600;
  line-height: 1.4;
  white-space: nowrap;
}
.source-status[data-kind="search"] {
  background: var(--el-color-primary);
  color: #fff;
}
.source-status[data-kind="matched"] {
  background: var(--el-color-success);
  color: #fff;
}
.source-status[data-kind="missing"] {
  background: var(--el-color-danger);
  color: #fff;
}
.source-group .source-context {
  margin: 3px 0 0;
  font-size: 11px;
  line-height: 1.5;
}
.source-group .source-quote {
  margin-bottom: 4px;
  padding: 0 0 0 7px;
  border: 0;
  border-inline-start: 2px solid var(--el-border-color-lighter);
  border-radius: 0;
  background: none;
}
.source-links {
  display: grid;
  gap: 7px;
  margin: 8px 0 0;
  padding-inline-start: 18px;
}
.source-links li {
  overflow-wrap: anywhere;
}
.source-links a,
.source-jump {
  color: var(--report-blue);
  text-decoration: underline;
  text-underline-offset: 2px;
}
.source-links a svg {
  vertical-align: -2px;
}
.cross-evidence-row {
  margin-block: 7px;
  padding-inline-start: 8px;
  color: var(--report-body);
}
.cross-evidence-row + .cross-evidence-row {
  padding-block-start: 7px;
  border-block-start: 1px solid
    color-mix(in srgb, var(--el-border-color-lighter) 45%, transparent);
}
.cross-evidence-heading {
  position: relative;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 3px 10px;
  color: var(--report-muted);
  font-size: 11px;
  line-height: 1.5;
}
.cross-evidence-heading::before {
  content: "";
  position: absolute;
  inset-inline-start: -8px;
  inset-block-start: 4px;
  width: 2px;
  height: 10px;
  border-radius: 1px;
  background: var(--el-border-color-lighter);
}
.cross-evidence-heading .evidence-platform-name {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--report-body);
  font-size: 12px;
}
.evidence-link-missing {
  color: var(--el-color-warning);
}
.cross-evidence-heading .source-jump {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: color-mix(in srgb, var(--report-muted) 65%, var(--report-body));
  text-decoration: none;
}
.cross-evidence-heading .source-jump span {
  text-decoration: underline;
  text-underline-offset: 2px;
}
.cross-evidence-content {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 2px 12px;
  margin-top: 2px;
}
.cross-evidence-content > * {
  min-width: 0;
  max-width: 100%;
}
.cross-evidence-row .evidence-markdown {
  width: auto;
  margin: 0;
}
.cross-evidence-row .evidence-markdown :deep(.md-editor-preview) {
  font-size: 12px;
  line-height: 1.5;
}
.cross-evidence-row .evidence-markdown :deep(.md-editor-preview p) {
  margin: 0;
}
.cross-evidence-row .source-links {
  display: flex;
  flex-wrap: wrap;
  gap: 3px 10px;
  margin: 0;
  padding: 0;
  font-size: 11px;
}
.cross-evidence-row .source-links a,
.cross-evidence-row .source-links .source-domain {
  display: inline;
}
.cross-evidence-row .source-links a svg {
  display: inline-block;
}
.cross-evidence-row .source-links .source-domain {
  font-size: inherit;
}
.cross-evidence-row .evidence-link-tail {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  white-space: nowrap;
}
.cross-evidence-row .evidence-link-tail .source-domain {
  margin-inline-start: 0;
}
.source-quote-label {
  margin-inline-end: 6px;
  color: var(--report-muted);
  font-weight: 600;
}
.source-context {
  margin: 3px 0 0;
  color: var(--report-muted);
  font-size: 12px;
}
.source-domain,
.source-matched {
  margin-inline-start: 8px;
  font-size: 12px;
}
.source-domain {
  color: var(--report-muted);
}
.source-matched {
  color: var(--report-teal-ink);
}
@media print {
  .overview-top [data-pdf-exclude],
  .competitor-search {
    display: none !important;
  }
  .more-metrics > .mini-metrics {
    display: grid !important;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 8px;
  }
  .mini-metrics > .mini {
    break-inside: avoid;
  }
  .more-metrics > .metric-findings {
    display: flex !important;
    flex-wrap: wrap;
    gap: 6px 8px;
  }
  .competitor-rows > .competitor-row + .competitor-row {
    margin-block-start: 8px;
  }
  .competitor-row {
    grid-template-columns: minmax(100px, 1fr) minmax(0, 3fr) auto;
    break-inside: avoid;
  }
  .competitor-row .tags {
    grid-column: auto;
  }
  .report-evidence > summary,
  .answer-item > summary {
    break-after: avoid;
  }
}
</style>

<style scoped src="./evidenceSummary.css"></style>
