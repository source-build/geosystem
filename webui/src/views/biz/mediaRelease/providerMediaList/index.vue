<template>
  <div class="provider-media-list vertical-layout" ref="scrollRef" @scroll.passive="handlePageScroll">
    <section class="media-filter-panel">
      <div class="media-type-tabs">
        <span class="media-type-tabs-label">媒体类型</span>
        <div class="media-type-tab-list">
          <button v-for="item in mediaTypeOptions" :key="item.key" type="button" class="media-type-tab"
            :class="{ 'is-active': selectedMediaType === item.key }" @click="handleMediaTypeChange(item.key)">
            <span class="media-type-dot" :class="`is-${item.key}`"></span>
            {{ item.label }}
          </button>
        </div>
      </div>

      <div class="media-filter-header">
        <div class="media-filter-heading">
          <span class="media-filter-icon">
            <el-icon>
              <HelpFilled />
            </el-icon>
          </span>
          <h3 class="media-filter-title">媒体筛选</h3>
        </div>
        <form class="media-search" @submit.prevent="handleMediaSearch">
          <span class="media-search-label">{{ mediaSearchLabel }}</span>
          <el-input v-model="mediaSearchInput" size="small" :placeholder="mediaSearchPlaceholder"
            :aria-label="mediaSearchLabel" clearable @clear="handleMediaSearch">
            <template #prefix>
              <el-icon>
                <Search />
              </el-icon>
            </template>
          </el-input>
        </form>
        <form v-if="isLocalMedia || isXiaohongshu || isShortVideo" class="media-search media-remarks-search" @submit.prevent="handleMediaSearch">
          <span class="media-search-label">备注</span>
          <el-input v-model="remarksSearchInput" size="small" placeholder="输入备注关键词后按 Enter 搜索" aria-label="备注" clearable
            @clear="handleMediaSearch">
            <template #prefix>
              <el-icon>
                <Search />
              </el-icon>
            </template>
          </el-input>
        </form>
        <div class="media-filter-spacer"></div>
        <div class="media-filter-actions">
          <span class="media-list-total">
            <template v-if="mediaLoading">正在查询媒体</template>
            <template v-else>共 <strong>{{ mediaTotal }}</strong> 个媒体</template>
          </span>
          <el-button icon="RefreshRight" link @click="handleMediaRefresh" style="font-size: 12px;">刷新列表</el-button>
          <el-button icon="Refresh" link @click="handleMediaReset" style="font-size: 12px;">清空筛选</el-button>
        </div>
      </div>

      <div v-loading="filterLoading" class="media-options">
          <template v-if="selectedMediaType === 'news'">
            <template v-for="row in normalFilterRows" :key="row.key">
              <div v-if="row.key !== 'contactShow'" class="media-option-row">
                <span class="media-option-label">{{ row.label }}</span>
                <div class="media-option-values">
                  <button type="button" class="media-option-chip"
                    :class="{ 'is-active': row.key === 'price' ? !hasNormalFilterSelection(row.key) && !hasCustomPrice : !hasNormalFilterSelection(row.key) }"
                    @click="handleNormalFilterSelect(row.key, undefined)">
                    不限
                  </button>
                  <button v-for="option in row.options" :key="getOptionId(option)" type="button"
                    class="media-option-chip" :class="{ 'is-active': normalFilterSelection[row.key] === getOptionId(option) }"
                    @click="handleNormalFilterSelect(row.key, getOptionId(option))">
                    {{ getOptionName(option) }}
                  </button>
                  <template v-if="row.key === 'nLink'">
                    <span class="media-option-sub-label">联系方式</span>
                    <button type="button" class="media-option-chip" :class="{ 'is-active': !hasNormalFilterSelection('contactShow') }"
                      @click="handleNormalFilterSelect('contactShow', undefined)">
                      不限
                    </button>
                    <button v-for="option in getNormalFilterOptions('contactShow')" :key="getOptionId(option)" type="button"
                      class="media-option-chip" :class="{ 'is-active': normalFilterSelection.contactShow === getOptionId(option) }"
                      @click="handleNormalFilterSelect('contactShow', getOptionId(option))">
                      {{ getOptionName(option) }}
                    </button>
                  </template>
                  <div v-if="row.key === 'price'" class="media-custom-price">
                    <el-input-number v-model="customPriceMin" :min="0" :precision="2" :controls="false" size="small"
                      placeholder="最低价" aria-label="自定义最低价" />
                    <span class="media-custom-price-separator">-</span>
                    <el-input-number v-model="customPriceMax" :min="0" :precision="2" :controls="false" size="small"
                      placeholder="最高价" aria-label="自定义最高价" />
                    <span class="media-custom-price-unit">元</span>
                    <button type="button" class="media-custom-price-confirm" :class="{ 'is-active': hasCustomPrice }"
                      :disabled="!hasCustomPriceDraft" @click="handleCustomPriceChange">确认</button>
                  </div>
                </div>
              </div>

              <div v-if="row.key === 'price' && showPropertyOptions" class="media-option-row">
                <span class="media-option-label">特殊类目</span>
                <div class="media-option-values">
                  <button type="button" class="media-option-chip" :class="{ 'is-active': !selectedPropertyId }"
                    @click="handleNormalPropertySelect(undefined)">
                    不限
                  </button>
                  <button v-for="option in visiblePropertyOptions" :key="getOptionId(option)" type="button"
                    class="media-option-chip" :class="{ 'is-active': selectedPropertyId === getOptionId(option) }"
                    @click="handleNormalPropertySelect(getOptionId(option))">
                    {{ getOptionName(option) }}
                  </button>
                </div>
              </div>
            </template>
            <div class="media-option-row">
              <span class="media-option-label">排序</span>
              <div class="media-option-values media-sort-options">
                <button type="button" class="media-option-chip" :class="{ 'is-active': !hasNormalSortSelection }"
                  @click="handleNormalSortReset">
                  默认
                </button>
                <button v-for="option in normalSortOptions" :key="option.key" type="button" class="media-sort-option"
                  :class="{ 'is-active': normalSortSelection[option.key] }"
                  :title="getNormalSortTitle(option.key, option.label)"
                  :aria-pressed="Boolean(normalSortSelection[option.key])"
                  @click="handleNormalSortLabelClick(option.key)">
                  <span>{{ option.label }}</span>
                  <span class="media-sort-triangles" aria-hidden="true">
                    <el-icon :class="{ 'is-active': normalSortSelection[option.key] === 'asc' }"><CaretTop /></el-icon>
                    <el-icon :class="{ 'is-active': normalSortSelection[option.key] === 'desc' }"><CaretBottom /></el-icon>
                  </span>
                </button>
              </div>
            </div>

            <div class="media-option-row favorite-group-filter-row">
              <span class="media-option-label">收藏分组</span>
              <div v-loading="favoriteGroupsLoading" class="media-option-values">
                <button type="button" class="media-option-chip" :class="{ 'is-active': favoriteGroupFilter === undefined }"
                  @click="handleFavoriteGroupFilterSelect(undefined)">
                  不限
                </button>
                <button type="button" class="media-option-chip" :class="{ 'is-active': favoriteGroupFilter === 'all' }"
                  @click="handleFavoriteGroupFilterSelect('all')">
                  全部收藏
                </button>
                <button v-for="group in favoriteGroups" :key="group.id" type="button" class="media-option-chip"
                  :class="{ 'is-active': String(favoriteGroupFilter) === String(group.id) }"
                  @click="handleFavoriteGroupFilterSelect(group.id)">
                  {{ group.name }}
                </button>
              </div>
            </div>
          </template>

          <template v-if="selectedMediaType === 'self'">
            <template v-for="row in selfMediaFilterRows" :key="row.key">
              <div v-if="row.key !== 'contactShow'" class="media-option-row">
                <span class="media-option-label">{{ row.label }}</span>
                <div class="media-option-values">
                  <button type="button" class="media-option-chip"
                    :class="{ 'is-active': row.key === 'price' ? !hasSelfFilterSelection(row.key) && !hasSelfCustomPrice : !hasSelfFilterSelection(row.key) }"
                    @click="handleSelfMediaFilterSelect(row.key, undefined)">
                    不限
                  </button>
                  <button v-for="option in row.options" :key="getOptionId(option)" type="button"
                    class="media-option-chip" :class="{ 'is-active': selfMediaFilterSelection[row.key] === getOptionId(option) }"
                    @click="handleSelfMediaFilterSelect(row.key, getOptionId(option))">
                    <svg v-if="row.key === 'certification'" class="media-verification-option-icon"
                      :class="`is-${getOptionId(option)}`" viewBox="0 0 1024 1024" aria-hidden="true">
                      <path d="M512.002133 512m-512 0a512 512 0 1 0 1024 0 512 512 0 1 0-1024 0Z" fill="#FFFFFF"></path>
                      <path d="M820.994133 325.461333c0 4.650667 0 4.650667-4.650666 9.301334l-306.133334 463.786666h-153.045333l-51.029333-431.36c0-18.517333-4.650667-27.818667-13.909334-37.12-4.650667-4.608-13.909333-13.866667-27.861333-13.866666l4.693333-18.56h143.786667c13.866667 0 27.776 4.650667 32.426667 9.258666 9.301333 9.301333 13.909333 23.210667 18.56 37.12l27.818666 296.832 157.696-282.88v-18.602666c0-4.608-4.608-13.909333-9.258666-13.909334-4.650667-4.650667-13.909333-4.650667-23.210667-9.258666l4.693333-18.56h166.954667c9.258667 0 18.56 0 23.168 4.650666 4.650667 4.608 9.301333 9.258667 9.301333 13.909334 4.608 4.608 4.608 9.258667 0 9.258666z m-310.784-324.693333C231.938133 0.768 0.002133 228.053333 0.002133 511.018667a508.757333 508.757333 0 0 0 510.208 510.208 508.757333 508.757333 0 0 0 510.208-510.208A508.757333 508.757333 0 0 0 510.210133 0.768z" fill="currentColor"></path>
                    </svg>
                    {{ getOptionName(option) }}
                  </button>
                  <template v-if="row.key === 'nLink'">
                    <span class="media-option-sub-label">联系方式</span>
                    <button type="button" class="media-option-chip" :class="{ 'is-active': !hasSelfFilterSelection('contactShow') }"
                      @click="handleSelfMediaFilterSelect('contactShow', undefined)">
                      不限
                    </button>
                    <button v-for="option in getSelfFilterOptions('contactShow')" :key="getOptionId(option)" type="button"
                      class="media-option-chip" :class="{ 'is-active': selfMediaFilterSelection.contactShow === getOptionId(option) }"
                      @click="handleSelfMediaFilterSelect('contactShow', getOptionId(option))">
                      {{ getOptionName(option) }}
                    </button>
                  </template>
                  <div v-if="row.key === 'price'" class="media-custom-price">
                    <el-input-number v-model="selfCustomPriceMin" :min="0" :precision="2" :controls="false" size="small"
                      placeholder="最低价" aria-label="自定义最低价" />
                    <span class="media-custom-price-separator">-</span>
                    <el-input-number v-model="selfCustomPriceMax" :min="0" :precision="2" :controls="false" size="small"
                      placeholder="最高价" aria-label="自定义最高价" />
                    <span class="media-custom-price-unit">元</span>
                    <button type="button" class="media-custom-price-confirm" :class="{ 'is-active': hasSelfCustomPrice }"
                      :disabled="!hasSelfCustomPriceDraft" @click="handleSelfCustomPriceChange">确认</button>
                  </div>
                </div>
              </div>
            </template>
            <div v-if="showPropertyOptions" class="media-option-row">
              <span class="media-option-label">特殊类目</span>
              <div class="media-option-values">
                <button type="button" class="media-option-chip" :class="{ 'is-active': !selectedPropertyId }"
                  @click="handleSelfPropertySelect(undefined)">
                  不限
                </button>
                <button v-for="option in visiblePropertyOptions" :key="getOptionId(option)" type="button"
                  class="media-option-chip" :class="{ 'is-active': selectedPropertyId === getOptionId(option) }"
                  @click="handleSelfPropertySelect(getOptionId(option))">
                  {{ getOptionName(option) }}
                </button>
              </div>
            </div>
            <div class="media-option-row">
              <span class="media-option-label">排序</span>
              <div class="media-option-values media-sort-options">
                <button type="button" class="media-option-chip" :class="{ 'is-active': !selfPriceSortOrder }"
                  @click="handleSelfPriceSortReset">
                  默认
                </button>
                <button type="button" class="media-sort-option" :class="{ 'is-active': selfPriceSortOrder }"
                  :title="getSelfPriceSortTitle" :aria-pressed="Boolean(selfPriceSortOrder)" @click="handleSelfPriceSortClick">
                  <span>价格</span>
                  <span class="media-sort-triangles" aria-hidden="true">
                    <el-icon :class="{ 'is-active': selfPriceSortOrder === 'asc' }"><CaretTop /></el-icon>
                    <el-icon :class="{ 'is-active': selfPriceSortOrder === 'desc' }"><CaretBottom /></el-icon>
                  </span>
                </button>
              </div>
            </div>
            <div class="media-option-row favorite-group-filter-row">
              <span class="media-option-label">收藏分组</span>
              <div v-loading="favoriteGroupsLoading" class="media-option-values">
                <button type="button" class="media-option-chip" :class="{ 'is-active': favoriteGroupFilter === undefined }"
                  @click="handleFavoriteGroupFilterSelect(undefined)">
                  不限
                </button>
                <button type="button" class="media-option-chip" :class="{ 'is-active': favoriteGroupFilter === 'all' }"
                  @click="handleFavoriteGroupFilterSelect('all')">
                  全部收藏
                </button>
                <button v-for="group in favoriteGroups" :key="group.id" type="button" class="media-option-chip"
                  :class="{ 'is-active': String(favoriteGroupFilter) === String(group.id) }"
                  @click="handleFavoriteGroupFilterSelect(group.id)">
                  {{ group.name }}
                </button>
              </div>
            </div>
          </template>

          <template v-if="selectedMediaType === 'wechat'">
            <template v-for="row in wechatMediaFilterRows" :key="row.key">
              <div v-if="row.key !== 'contactShow'" class="media-option-row">
                <el-select
                  v-if="row.key === 'headlinePrice'"
                  :model-value="wechatPriceField"
                  class="media-price-field-select"
                  size="small"
                  @change="handleWechatPriceFieldSelect"
                >
                  <el-option
                    v-for="option in wechatPriceFieldOptions"
                    :key="option.value"
                    :label="option.label"
                    :value="option.value"
                  />
                </el-select>
                <span v-else class="media-option-label">{{ row.label }}</span>
                <div class="media-option-values">
                  <button type="button" class="media-option-chip" :class="{ 'is-active': !hasWechatMediaFilterSelection(row.key) }"
                    @click="handleWechatMediaFilterSelect(row.key, undefined)">
                    不限
                  </button>
                  <button v-for="option in row.options" :key="getOptionId(option)" type="button"
                    class="media-option-chip" :class="{ 'is-active': wechatMediaFilterSelection[row.key] === getOptionId(option) }"
                    @click="handleWechatMediaFilterSelect(row.key, getOptionId(option))">
                    {{ getOptionName(option) }}
                  </button>
                  <template v-if="row.key === 'nLink'">
                    <span class="media-option-sub-label">联系方式</span>
                    <button type="button" class="media-option-chip" :class="{ 'is-active': !hasWechatMediaFilterSelection('contactShow') }"
                      @click="handleWechatMediaFilterSelect('contactShow', undefined)">
                      不限
                    </button>
                    <button v-for="option in getWechatMediaFilterOptions('contactShow')" :key="getOptionId(option)" type="button"
                      class="media-option-chip" :class="{ 'is-active': wechatMediaFilterSelection.contactShow === getOptionId(option) }"
                      @click="handleWechatMediaFilterSelect('contactShow', getOptionId(option))">
                      {{ getOptionName(option) }}
                    </button>
                  </template>
                </div>
              </div>

              <div v-if="row.key === 'headlinePrice' && showPropertyOptions" class="media-option-row">
                <span class="media-option-label">特殊类目</span>
                <div class="media-option-values">
                  <button type="button" class="media-option-chip" :class="{ 'is-active': !selectedPropertyId }"
                    @click="handleWechatPropertySelect(undefined)">
                    不限
                  </button>
                  <button v-for="option in visiblePropertyOptions" :key="getOptionId(option)" type="button"
                    class="media-option-chip" :class="{ 'is-active': selectedPropertyId === getOptionId(option) }"
                    @click="handleWechatPropertySelect(getOptionId(option))">
                    {{ getOptionName(option) }}
                  </button>
                </div>
              </div>
            </template>
            <div class="media-option-row">
              <span class="media-option-label">排序</span>
              <div class="media-option-values media-sort-options">
                <button type="button" class="media-option-chip" :class="{ 'is-active': !wechatPriceSortOrder }"
                  @click="handleWechatPriceSortReset">
                  默认
                </button>
                <button type="button" class="media-sort-option" :class="{ 'is-active': wechatPriceSortOrder }"
                  :title="getWechatPriceSortTitle" :aria-pressed="Boolean(wechatPriceSortOrder)" @click="handleWechatPriceSortClick">
                  <span>价格</span>
                  <span class="media-sort-triangles" aria-hidden="true">
                    <el-icon :class="{ 'is-active': wechatPriceSortOrder === 'asc' }"><CaretTop /></el-icon>
                    <el-icon :class="{ 'is-active': wechatPriceSortOrder === 'desc' }"><CaretBottom /></el-icon>
                  </span>
                </button>
              </div>
            </div>
            <div class="media-option-row favorite-group-filter-row">
              <span class="media-option-label">收藏分组</span>
              <div v-loading="favoriteGroupsLoading" class="media-option-values">
                <button type="button" class="media-option-chip" :class="{ 'is-active': favoriteGroupFilter === undefined }"
                  @click="handleFavoriteGroupFilterSelect(undefined)">
                  不限
                </button>
                <button type="button" class="media-option-chip" :class="{ 'is-active': favoriteGroupFilter === 'all' }"
                  @click="handleFavoriteGroupFilterSelect('all')">
                  全部收藏
                </button>
                <button v-for="group in favoriteGroups" :key="group.id" type="button" class="media-option-chip"
                  :class="{ 'is-active': String(favoriteGroupFilter) === String(group.id) }"
                  @click="handleFavoriteGroupFilterSelect(group.id)">
                  {{ group.name }}
                </button>
              </div>
            </div>
          </template>

          <template v-if="selectedMediaType === 'weibo'">
            <template v-for="row in weiboMediaFilterRows" :key="row.key">
              <div v-if="row.key !== 'contactShow'" class="media-option-row">
                <el-select
                  v-if="row.key === 'price'"
                  :model-value="weiboPriceField"
                  class="media-price-field-select"
                  size="small"
                  @change="handleWeiboPriceFieldSelect"
                >
                  <el-option
                    v-for="option in weiboPriceFieldOptions"
                    :key="option.value"
                    :label="option.label"
                    :value="option.value"
                  />
                </el-select>
                <span v-else class="media-option-label">{{ row.label }}</span>
                <div class="media-option-values">
                  <button type="button" class="media-option-chip" :class="{ 'is-active': !hasWeiboMediaFilterSelection(row.key) }"
                    @click="handleWeiboMediaFilterSelect(row.key, undefined)">
                    不限
                  </button>
                  <button v-for="option in row.options" :key="getOptionId(option)" type="button"
                    class="media-option-chip" :class="{ 'is-active': weiboMediaFilterSelection[row.key] === getOptionId(option) }"
                    @click="handleWeiboMediaFilterSelect(row.key, getOptionId(option))">
                    <svg v-if="row.key === 'certification'" class="media-verification-option-icon"
                      :class="`is-${getOptionId(option)}`" viewBox="0 0 1024 1024" aria-hidden="true">
                      <path d="M512.002133 512m-512 0a512 512 0 1 0 1024 0 512 512 0 1 0-1024 0Z" fill="#FFFFFF"></path>
                      <path d="M820.994133 325.461333c0 4.650667 0 4.650667-4.650666 9.301334l-306.133334 463.786666h-153.045333l-51.029333-431.36c0-18.517333-4.650667-27.818667-13.909334-37.12-4.650667-4.608-13.909333-13.866667-27.861333-13.866666l4.693333-18.56h143.786667c13.866667 0 27.776 4.650667 32.426667 9.258666 9.301333 9.301333 13.909333 23.210667 18.56 37.12l27.818666 296.832 157.696-282.88v-18.602666c0-4.608-4.608-13.909333-9.258666-13.909334-4.650667-4.650667-13.909333-4.650667-23.210667-9.258666l4.693333-18.56h166.954667c9.258667 0 18.56 0 23.168 4.650666 4.650667 4.608 9.301333 9.258667 9.301333 13.909334 4.608 4.608 4.608 9.258667 0 9.258666z m-310.784-324.693333C231.938133 0.768 0.002133 228.053333 0.002133 511.018667a508.757333 508.757333 0 0 0 510.208 510.208 508.757333 508.757333 0 0 0 510.208-510.208A508.757333 508.757333 0 0 0 510.210133 0.768z" fill="currentColor"></path>
                    </svg>
                    {{ getOptionName(option) }}
                  </button>
                  <template v-if="row.key === 'nLink'">
                    <span class="media-option-sub-label">联系方式</span>
                    <button type="button" class="media-option-chip" :class="{ 'is-active': !hasWeiboMediaFilterSelection('contactShow') }"
                      @click="handleWeiboMediaFilterSelect('contactShow', undefined)">
                      不限
                    </button>
                    <button v-for="option in getWeiboMediaFilterOptions('contactShow')" :key="getOptionId(option)" type="button"
                      class="media-option-chip" :class="{ 'is-active': weiboMediaFilterSelection.contactShow === getOptionId(option) }"
                      @click="handleWeiboMediaFilterSelect('contactShow', getOptionId(option))">
                      {{ getOptionName(option) }}
                    </button>
                  </template>
                </div>
              </div>

              <div v-if="row.key === 'price' && showPropertyOptions" class="media-option-row">
                <span class="media-option-label">特殊类目</span>
                <div class="media-option-values">
                  <button type="button" class="media-option-chip" :class="{ 'is-active': !selectedPropertyId }"
                    @click="handleWeiboPropertySelect(undefined)">
                    不限
                  </button>
                  <button v-for="option in visiblePropertyOptions" :key="getOptionId(option)" type="button"
                    class="media-option-chip" :class="{ 'is-active': selectedPropertyId === getOptionId(option) }"
                    @click="handleWeiboPropertySelect(getOptionId(option))">
                    {{ getOptionName(option) }}
                  </button>
                </div>
              </div>
            </template>
            <div class="media-option-row">
              <span class="media-option-label">排序</span>
              <div class="media-option-values media-sort-options">
                <button type="button" class="media-option-chip" :class="{ 'is-active': !weiboPriceSortOrder }"
                  @click="handleWeiboPriceSortReset">
                  默认
                </button>
                <button type="button" class="media-sort-option" :class="{ 'is-active': weiboPriceSortOrder }"
                  :title="getWeiboPriceSortTitle" :aria-pressed="Boolean(weiboPriceSortOrder)" @click="handleWeiboPriceSortClick">
                  <span>价格</span>
                  <span class="media-sort-triangles" aria-hidden="true">
                    <el-icon :class="{ 'is-active': weiboPriceSortOrder === 'asc' }"><CaretTop /></el-icon>
                    <el-icon :class="{ 'is-active': weiboPriceSortOrder === 'desc' }"><CaretBottom /></el-icon>
                  </span>
                </button>
              </div>
            </div>
            <div class="media-option-row favorite-group-filter-row">
              <span class="media-option-label">收藏分组</span>
              <div v-loading="favoriteGroupsLoading" class="media-option-values">
                <button type="button" class="media-option-chip" :class="{ 'is-active': favoriteGroupFilter === undefined }"
                  @click="handleFavoriteGroupFilterSelect(undefined)">
                  不限
                </button>
                <button type="button" class="media-option-chip" :class="{ 'is-active': favoriteGroupFilter === 'all' }"
                  @click="handleFavoriteGroupFilterSelect('all')">
                  全部收藏
                </button>
                <button v-for="group in favoriteGroups" :key="group.id" type="button" class="media-option-chip"
                  :class="{ 'is-active': String(favoriteGroupFilter) === String(group.id) }"
                  @click="handleFavoriteGroupFilterSelect(group.id)">
                  {{ group.name }}
                </button>
              </div>
            </div>
          </template>

          <template v-if="selectedMediaType === 'xiaohongshu'">
            <div class="media-option-row">
              <span class="media-option-label">行业分类</span>
              <div class="media-option-values">
                <button type="button" class="media-option-chip" :class="{ 'is-active': !xiaohongshuIndustryType }"
                  @click="handleXiaohongshuIndustrySelect(undefined)">
                  不限
                </button>
                <button v-for="option in xiaohongshuIndustryOptions" :key="getOptionId(option)" type="button"
                  class="media-option-chip" :class="{ 'is-active': xiaohongshuIndustryType === getOptionId(option) }"
                  @click="handleXiaohongshuIndustrySelect(getOptionId(option))">
                  {{ getOptionName(option) }}
                </button>
              </div>
            </div>

            <template v-for="row in xiaohongshuFilterRows" :key="row.key">
              <div class="media-option-row">
                <el-select v-if="row.key === 'price'" :model-value="xiaohongshuPriceType"
                  class="media-price-field-select xiaohongshu-price-field-select" size="small"
                  @change="handleXiaohongshuPriceTypeSelect">
                  <el-option v-for="option in xiaohongshuPriceTypeOptions" :key="option.value" :label="option.label"
                    :value="option.value" />
                </el-select>
                <span v-else class="media-option-label">{{ row.label }}</span>
                <div class="media-option-values">
                  <button type="button" class="media-option-chip"
                    :class="{ 'is-active': row.key === 'fans' ? !hasXiaohongshuFilterSelection(row.key) && !hasXiaohongshuCustomFans : row.key === 'price' ? !hasXiaohongshuFilterSelection(row.key) && !hasXiaohongshuCustomPrice : !hasXiaohongshuFilterSelection(row.key) }"
                    @click="handleXiaohongshuFilterSelect(row.key, undefined)">
                    不限
                  </button>
                  <button v-for="option in row.options" :key="getOptionId(option)" type="button" class="media-option-chip"
                    :class="{ 'is-active': xiaohongshuFilterSelection[row.key] === getOptionId(option) }"
                    @click="handleXiaohongshuFilterSelect(row.key, getOptionId(option))">
                    {{ getOptionName(option) }}
                  </button>
                  <div v-if="row.key === 'fans'" class="media-custom-price">
                    <el-input-number v-model="xiaohongshuCustomFansMin" :min="0" :precision="0" :controls="false" size="small"
                      placeholder="最低粉丝数" aria-label="最低粉丝数" />
                    <span class="media-custom-price-separator">-</span>
                    <el-input-number v-model="xiaohongshuCustomFansMax" :min="0" :precision="0" :controls="false" size="small"
                      placeholder="最高粉丝数" aria-label="最高粉丝数" />
                    <span class="media-custom-price-unit">粉丝</span>
                    <button type="button" class="media-custom-price-confirm" :class="{ 'is-active': hasXiaohongshuCustomFans }"
                      :disabled="!hasXiaohongshuCustomFansDraft" @click="handleXiaohongshuCustomFansChange">确认</button>
                  </div>
                  <div v-else-if="row.key === 'price'" class="media-custom-price">
                    <el-input-number v-model="xiaohongshuCustomPriceMin" :min="0" :precision="2" :controls="false" size="small"
                      placeholder="最低价" aria-label="小红书自定义最低价" />
                    <span class="media-custom-price-separator">-</span>
                    <el-input-number v-model="xiaohongshuCustomPriceMax" :min="0" :precision="2" :controls="false" size="small"
                      placeholder="最高价" aria-label="小红书自定义最高价" />
                    <span class="media-custom-price-unit">元</span>
                    <button type="button" class="media-custom-price-confirm" :class="{ 'is-active': hasXiaohongshuCustomPrice }"
                      :disabled="!hasXiaohongshuCustomPriceDraft" @click="handleXiaohongshuCustomPriceChange">确认</button>
                  </div>
                </div>
              </div>
            </template>

            <div class="media-option-row">
              <span class="media-option-label">排序</span>
              <div class="media-option-values media-sort-options">
                <button type="button" class="media-option-chip" :class="{ 'is-active': !xiaohongshuPriceSortOrder }"
                  @click="handleXiaohongshuPriceSortReset">
                  默认
                </button>
                <button type="button" class="media-sort-option" :class="{ 'is-active': xiaohongshuPriceSortOrder }"
                  :title="getXiaohongshuPriceSortTitle" :aria-pressed="Boolean(xiaohongshuPriceSortOrder)"
                  @click="handleXiaohongshuPriceSortClick">
                  <span>价格</span>
                  <span class="media-sort-triangles" aria-hidden="true">
                    <el-icon :class="{ 'is-active': xiaohongshuPriceSortOrder === 'asc' }"><CaretTop /></el-icon>
                    <el-icon :class="{ 'is-active': xiaohongshuPriceSortOrder === 'desc' }"><CaretBottom /></el-icon>
                  </span>
                </button>
              </div>
            </div>

            <div class="media-option-row favorite-group-filter-row">
              <span class="media-option-label">收藏分组</span>
              <div v-loading="favoriteGroupsLoading" class="media-option-values">
                <button type="button" class="media-option-chip" :class="{ 'is-active': favoriteGroupFilter === undefined }"
                  @click="handleFavoriteGroupFilterSelect(undefined)">
                  不限
                </button>
                <button type="button" class="media-option-chip" :class="{ 'is-active': favoriteGroupFilter === 'all' }"
                  @click="handleFavoriteGroupFilterSelect('all')">
                  全部收藏
                </button>
                <button v-for="group in favoriteGroups" :key="group.id" type="button" class="media-option-chip"
                  :class="{ 'is-active': String(favoriteGroupFilter) === String(group.id) }"
                  @click="handleFavoriteGroupFilterSelect(group.id)">
                  {{ group.name }}
                </button>
              </div>
            </div>
          </template>

          <template v-if="isShortVideo">
            <template v-for="row in shortVideoFilterRows" :key="row.key">
              <div class="media-option-row">
                <span class="media-option-label">{{ row.label }}</span>
                <div class="media-option-values">
                  <button type="button" class="media-option-chip"
                    :class="{ 'is-active': row.key === 'fans' ? !hasShortVideoFilterSelection(row.key) && !hasShortVideoCustomFans : row.key === 'price' ? !hasShortVideoFilterSelection(row.key) && !hasShortVideoCustomPrice : !hasShortVideoFilterSelection(row.key) }"
                    @click="handleShortVideoFilterSelect(row.key, undefined)">
                    不限
                  </button>
                  <template v-if="row.key === 'gender'">
                    <span class="media-option-sub-label">性别</span>
                  </template>
                  <button v-for="option in row.options" :key="getOptionId(option)" type="button" class="media-option-chip"
                    :class="{ 'is-active': shortVideoFilterSelection[row.key] === getOptionId(option) }"
                    @click="handleShortVideoFilterSelect(row.key, getOptionId(option))">
                    {{ getOptionName(option) }}
                  </button>
                  <div v-if="row.key === 'fans'" class="media-custom-price">
                    <el-input-number v-model="shortVideoCustomFansMin" :min="0" :precision="0" :controls="false" size="small"
                      placeholder="最低粉丝数" aria-label="短视频最低粉丝数" />
                    <span class="media-custom-price-separator">-</span>
                    <el-input-number v-model="shortVideoCustomFansMax" :min="0" :precision="0" :controls="false" size="small"
                      placeholder="最高粉丝数" aria-label="短视频最高粉丝数" />
                    <span class="media-custom-price-unit">粉丝</span>
                    <button type="button" class="media-custom-price-confirm" :class="{ 'is-active': hasShortVideoCustomFans }"
                      :disabled="!hasShortVideoCustomFansDraft" @click="handleShortVideoCustomFansChange">确认</button>
                  </div>
                  <div v-else-if="row.key === 'price'" class="media-custom-price">
                    <el-input-number v-model="shortVideoCustomPriceMin" :min="0" :precision="2" :controls="false" size="small"
                      placeholder="最低价" aria-label="短视频自定义最低价" />
                    <span class="media-custom-price-separator">-</span>
                    <el-input-number v-model="shortVideoCustomPriceMax" :min="0" :precision="2" :controls="false" size="small"
                      placeholder="最高价" aria-label="短视频自定义最高价" />
                    <span class="media-custom-price-unit">元</span>
                    <button type="button" class="media-custom-price-confirm" :class="{ 'is-active': hasShortVideoCustomPrice }"
                      :disabled="!hasShortVideoCustomPriceDraft" @click="handleShortVideoCustomPriceChange">确认</button>
                  </div>
                </div>
              </div>
            </template>

            <div class="media-option-row">
              <span class="media-option-label">排序</span>
              <div class="media-option-values media-sort-options">
                <button type="button" class="media-option-chip" :class="{ 'is-active': !shortVideoPriceSortOrder }"
                  @click="handleShortVideoPriceSortReset">
                  默认
                </button>
                <button type="button" class="media-sort-option" :class="{ 'is-active': shortVideoPriceSortOrder }"
                  :title="getShortVideoPriceSortTitle" :aria-pressed="Boolean(shortVideoPriceSortOrder)"
                  @click="handleShortVideoPriceSortClick">
                  <span>价格</span>
                  <span class="media-sort-triangles" aria-hidden="true">
                    <el-icon :class="{ 'is-active': shortVideoPriceSortOrder === 'asc' }"><CaretTop /></el-icon>
                    <el-icon :class="{ 'is-active': shortVideoPriceSortOrder === 'desc' }"><CaretBottom /></el-icon>
                  </span>
                </button>
              </div>
            </div>

            <div class="media-option-row favorite-group-filter-row">
              <span class="media-option-label">收藏分组</span>
              <div v-loading="favoriteGroupsLoading" class="media-option-values">
                <button type="button" class="media-option-chip" :class="{ 'is-active': favoriteGroupFilter === undefined }"
                  @click="handleFavoriteGroupFilterSelect(undefined)">
                  不限
                </button>
                <button type="button" class="media-option-chip" :class="{ 'is-active': favoriteGroupFilter === 'all' }"
                  @click="handleFavoriteGroupFilterSelect('all')">
                  全部收藏
                </button>
                <button v-for="group in favoriteGroups" :key="group.id" type="button" class="media-option-chip"
                  :class="{ 'is-active': String(favoriteGroupFilter) === String(group.id) }"
                  @click="handleFavoriteGroupFilterSelect(group.id)">
                  {{ group.name }}
                </button>
              </div>
            </div>
          </template>

        <p v-if="!filterLoading && !normalCategoryRoots.length" class="media-filter-status" role="status">
          部分渠道分类暂不可用，已显示可用的筛选项。
        </p>
        <el-empty v-if="!filterLoading && !hasFilterOptions" description="暂无该媒体类型的筛选项" :image-size="56" />
      </div>
    </section>

    <WechatMediaList v-if="isWechatMedia" :rows="normalMediaList" :tag-names="normalMediaTagNames"
      :loading="mediaLoading" :loading-more="normalMediaLoadingMore" :load-error="normalMediaLoadError"
      :has-more="normalMediaHasMore" :favorite-provider-media-ids="favoriteProviderMediaIds"
      :favorite-pending-provider-media-ids="favoritePendingProviderMediaIds" @submit="handleOpenSubmissionDialog"
      @favorite="handleToggleFavorite" @retry-load-more="loadNextNormalMediaPage" />

    <WeiboMediaList v-else-if="selectedMediaType === 'weibo'" :rows="normalMediaList" :tag-names="normalMediaTagNames"
      :loading="mediaLoading" :loading-more="normalMediaLoadingMore" :load-error="normalMediaLoadError"
      :has-more="normalMediaHasMore" :favorite-provider-media-ids="favoriteProviderMediaIds"
      :favorite-pending-provider-media-ids="favoritePendingProviderMediaIds" @submit="handleOpenSubmissionDialog"
      @favorite="handleToggleFavorite" @retry-load-more="loadNextNormalMediaPage" />

    <XiaohongshuMediaList v-else-if="isXiaohongshu" :rows="normalMediaList" :industry-names="xiaohongshuIndustryNames"
      :loading="mediaLoading" :loading-more="normalMediaLoadingMore" :load-error="normalMediaLoadError" :has-more="normalMediaHasMore"
      :favorite-provider-media-ids="favoriteProviderMediaIds"
      :favorite-pending-provider-media-ids="favoritePendingProviderMediaIds" @submit="handleOpenSubmissionDialog"
      @favorite="handleToggleFavorite" @retry-load-more="loadNextNormalMediaPage" />

    <ShortVideoMediaList v-else-if="isShortVideo" :rows="normalMediaList" :platform-names="shortVideoPlatformNames"
      :selected-industry="shortVideoSelectedIndustry" :loading="mediaLoading" :loading-more="normalMediaLoadingMore"
      :load-error="normalMediaLoadError"
      :has-more="normalMediaHasMore" :favorite-provider-media-ids="favoriteProviderMediaIds"
      :favorite-pending-provider-media-ids="favoritePendingProviderMediaIds" @submit="handleOpenSubmissionDialog"
      @favorite="handleToggleFavorite" @retry-load-more="loadNextNormalMediaPage" />

    <NormalMediaList v-else-if="isLocalMedia" :rows="normalMediaList" :tag-names="normalMediaTagNames"
      :category-id="selectedMediaType === 'self' ? 2 : 1" :loading="mediaLoading" :loading-more="normalMediaLoadingMore" :load-error="normalMediaLoadError"
      :has-more="normalMediaHasMore" :favorite-provider-media-ids="favoriteProviderMediaIds"
      :favorite-pending-provider-media-ids="favoritePendingProviderMediaIds" @submit="handleOpenSubmissionDialog"
      @favorite="handleToggleFavorite" @retry-load-more="loadNextNormalMediaPage" />

    <el-dialog v-model="favoriteDialogShow" title="收藏媒体" destroy-on-close append-to-body align-center width="440px">
      <div v-if="favoriteMediaRow" class="favorite-media-info">
        <div class="favorite-media-logo">
          <img v-if="getMediaLogo(favoriteMediaRow)" :src="getMediaLogo(favoriteMediaRow)" :alt="getMediaName(favoriteMediaRow)" />
          <span v-else>{{ getMediaInitial(getMediaName(favoriteMediaRow)) }}</span>
        </div>
        <div class="favorite-media-meta">
          <strong class="favorite-media-name">{{ getMediaName(favoriteMediaRow) }}</strong>
          <span class="favorite-media-price">参考价格 <em>{{ formatMediaPrice(getFavoriteMediaPrice(favoriteMediaRow)) }}</em> 元</span>
        </div>
      </div>
      <el-form label-position="top" class="favorite-form">
        <el-form-item label="收藏分组">
          <el-select v-model="favoriteFormGroup" filterable allow-create default-first-option clearable
            placeholder="选择已有分组，或输入名称创建新分组" style="width: 100%" :loading="favoriteGroupsLoading">
            <el-option v-for="group in favoriteGroups" :key="group.id" :label="group.name" :value="group.id" />
          </el-select>
          <div class="favorite-form-tip">可直接输入分组名称创建新分组。</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="favoriteDialogShow = false">取消</el-button>
        <el-button type="primary" :loading="favoriteLoading" @click="submitFavorite">确认收藏</el-button>
      </template>
    </el-dialog>

    <ProviderMediaSubmissionDialog
      v-if="selectedMediaType === 'news'"
      v-model="submissionDialogShow"
      :media-row="submissionMediaRow"
      media-type-label="网媒"
      @close="submissionMediaRow = null"
    />

    <SelfMediaSubmissionDialog
      v-if="selectedMediaType === 'self'"
      v-model="submissionDialogShow"
      :media-row="submissionMediaRow"
      @close="submissionMediaRow = null"
    />

    <WechatMediaSubmissionDialog
      v-if="selectedMediaType === 'wechat'"
      v-model="submissionDialogShow"
      :media-row="submissionMediaRow"
      @close="submissionMediaRow = null"
    />

    <WeiboMediaSubmissionDialog
      v-if="selectedMediaType === 'weibo'"
      v-model="submissionDialogShow"
      :media-row="submissionMediaRow"
      @close="submissionMediaRow = null"
    />

    <XiaohongshuMediaSubmissionDialog
      v-if="isXiaohongshu"
      v-model="submissionDialogShow"
      :media-row="submissionMediaRow"
      :industry-names="xiaohongshuIndustryNames"
      @close="submissionMediaRow = null"
    />

    <ShortVideoMediaSubmissionDialog
      v-if="isShortVideo"
      v-model="submissionDialogShow"
      :media-row="submissionMediaRow"
      @close="submissionMediaRow = null"
    />
  </div>
</template>

<script setup lang="ts" name="providerMediaList">
import { isCategoryLabel } from "./categoryLabels";
import NormalMediaList from "./components/NormalMediaList.vue";
import WechatMediaList from "./components/WechatMediaList.vue";
import WeiboMediaList from "./components/WeiboMediaList.vue";
import XiaohongshuMediaList from "./components/XiaohongshuMediaList.vue";
import ShortVideoMediaList from "./components/ShortVideoMediaList.vue";
import ProviderMediaSubmissionDialog from "./components/ProviderMediaSubmissionDialog.vue";
import SelfMediaSubmissionDialog from "./components/SelfMediaSubmissionDialog.vue";
import WechatMediaSubmissionDialog from "./components/WechatMediaSubmissionDialog.vue";
import WeiboMediaSubmissionDialog from "./components/WeiboMediaSubmissionDialog.vue";
import XiaohongshuMediaSubmissionDialog from "./components/XiaohongshuMediaSubmissionDialog.vue";
import ShortVideoMediaSubmissionDialog from "./components/ShortVideoMediaSubmissionDialog.vue";
import {
  createCemaMarketingFavorite,
  createCemaMarketingFavoriteGroup,
  deleteCemaMarketingFavoriteByMedia,
  queryCemaMarketingCategoryList,
  queryCatalogFacets,
  queryCemaMarketingFavoriteGroupList,
  queryCemaMarketingFavoriteIds,
  queryCemaMarketingMediaList,
  queryCemaMarketingPropertyList,
  queryCemaMarketingShortVideoList,
  queryCemaMarketingXiaohongshuCategoryList,
  queryCemaMarketingXiaohongshuList,
} from "@/api/biz/providerMediaResources";

const mediaTypeOptions = [
  { key: "news", label: "网媒", listType: "normal", propertyKey: "Show1" },
  { key: "self", label: "自媒体", listType: "normal", propertyKey: "Show2" },
  { key: "wechat", label: "公众号", listType: "normal", propertyKey: "Show3" },
  { key: "weibo", label: "微博", listType: "normal", propertyKey: "Show4" },
  { key: "xiaohongshu", label: "小红书", listType: "xiaohongshu" },
  { key: "shortVideo", label: "短视频", listType: "shortVideo" },
];

const normalSortOptions = [
  { key: "price", label: "价格" },
  { key: "pc_weight", label: "电脑权重" },
  { key: "mobile_weight", label: "移动权重" },
] as const;

type NormalSortBy = typeof normalSortOptions[number]["key"];
type NormalSortOrder = "asc" | "desc";
type WechatPriceField = "price0" | "price02";
type WeiboPriceField = "price0" | "price02" | "price03";
type XiaohongshuPriceType = 1 | 2;

const wechatPriceFieldOptions: Array<{ value: WechatPriceField; label: string }> = [
  { value: "price0", label: "头条价格" },
  { value: "price02", label: "次条价格" },
];

const weiboPriceFieldOptions: Array<{ value: WeiboPriceField; label: string }> = [
  { value: "price0", label: "直发价格" },
  { value: "price02", label: "转发价格" },
  { value: "price03", label: "任务价格" },
];

const xiaohongshuPriceTypeOptions: Array<{ value: XiaohongshuPriceType; label: string }> = [
  { value: 1, label: "图文价格" },
  { value: 2, label: "视频价格" },
];

const normalFilterDefinitions = [
  { key: "portal", label: "门户类型", categoryId: 4, aliases: ["门户类型", "门户"] },
  { key: "channel", label: "频道类型", categoryId: 2, aliases: ["频道类型", "频道"] },
  { key: "region", label: "所属区域", categoryId: 1, aliases: ["覆盖地区", "所属区域", "地区"] },
  { key: "inclusion", label: "收录效果", categoryId: 3, aliases: ["收录类型", "收录效果", "收录"] },
  { key: "price", label: "价格区间", categoryId: 92, aliases: ["价格区间", "价格"] },
  { key: "geo", label: "AI收录", categoryId: 311, aliases: ["可发GEO排名", "AI收录", "GEO"] },
  {
    key: "nLink",
    label: "内链能力",
    staticOptions: [
      { id: true, name: "可发内链" },
      { id: false, name: "不可发内链" },
    ],
  },
  {
    key: "contactShow",
    label: "联系方式",
    staticOptions: [
      { id: true, name: "可发联系方式" },
      { id: false, name: "不可发联系方式" },
    ],
  },
];

const selfMediaFilterDefinitions = [
  { key: "platform", label: "所属平台", categoryId: 98, aliases: ["自媒体平台", "所属平台", "平台"] },
  { key: "industry", label: "行业类型", categoryId: 99, aliases: ["自媒体行业类型", "行业类型", "行业"] },
  { key: "region", label: "所属区域", categoryId: 1, aliases: ["覆盖地区", "所属区域", "地区"] },
  { key: "fans", label: "粉丝数", categoryId: 151, aliases: ["粉丝数", "粉丝"] },
  { key: "reading", label: "平均阅读数", categoryId: 152, aliases: ["平均阅读数", "阅读数", "平均阅读"] },
  { key: "price", label: "价格区间", categoryId: 92, aliases: ["价格区间", "价格"] },
  {
    key: "nLink",
    label: "内链能力",
    staticOptions: [
      { id: true, name: "可发内链" },
      { id: false, name: "不可发内链" },
    ],
  },
  {
    key: "contactShow",
    label: "联系方式",
    staticOptions: [
      { id: true, name: "可发联系方式" },
      { id: false, name: "不可发联系方式" },
    ],
  },
  {
    key: "official",
    label: "官方媒体",
    staticOptions: [
      { id: "official", name: "官方自媒体" },
      { id: "nonOfficial", name: "非官方自媒体" },
    ],
  },
  {
    key: "certification",
    label: "账号认证",
    staticOptions: [
      { id: "yellowV", name: "黄V认证" },
      { id: "blueV", name: "蓝V认证" },
      { id: "redV", name: "红V认证" },
    ],
  },
];

const wechatMediaFilterDefinitions = [
  { key: "industry", label: "行业类型", categoryId: 99, aliases: ["行业类型", "自媒体行业类型", "行业"] },
  { key: "region", label: "所属区域", categoryId: 1, aliases: ["覆盖地区", "所属区域", "地区"] },
  { key: "referenceFans", label: "参考粉丝数", categoryId: 208, aliases: ["微信参考粉丝数", "参考粉丝数", "粉丝数"] },
  { key: "referenceReading", label: "参考阅读数", categoryId: 209, aliases: ["微信参考阅读数", "参考阅读数", "阅读数"] },
  {
    key: "official",
    label: "官方媒体",
    staticOptions: [
      { id: "official", name: "官方自媒体" },
      { id: "nonOfficial", name: "非官方自媒体" },
    ],
  },
  { key: "headlinePrice", label: "头条价格", categoryId: 210, aliases: ["微信参考价格", "头条价格", "参考价格"] },
  {
    key: "nLink",
    label: "内链能力",
    staticOptions: [
      { id: true, name: "可发内链" },
      { id: false, name: "不可发内链" },
    ],
  },
  {
    key: "contactShow",
    label: "联系方式",
    staticOptions: [
      { id: true, name: "可发联系方式" },
      { id: false, name: "不可发联系方式" },
    ],
  },
];

const weiboMediaFilterDefinitions = [
  { key: "industry", label: "行业类型", categoryId: 99, aliases: ["微博行业类型", "行业类型", "自媒体行业类型", "行业"] },
  { key: "region", label: "所属区域", categoryId: 1, aliases: ["覆盖地区", "所属区域", "地区"] },
  {
    key: "certification",
    label: "V认证",
    staticOptions: [
      { id: "unverified", name: "未认证" },
      { id: "blueV", name: "蓝V认证" },
      { id: "yellowV", name: "黄V认证" },
      { id: "orangeV", name: "橙V认证" },
    ],
  },
  { key: "fans", label: "参考粉丝数", categoryId: 151, aliases: ["微博参考粉丝数", "参考粉丝数", "粉丝数", "粉丝"] },
  { key: "price", label: "价格区间", categoryId: 92, aliases: ["微博参考价格", "参考价格", "价格区间", "价格"] },
  {
    key: "official",
    label: "官方媒体",
    staticOptions: [
      { id: "official", name: "官方媒体" },
      { id: "nonOfficial", name: "非官方媒体" },
    ],
  },
  {
    key: "nLink",
    label: "内链能力",
    staticOptions: [
      { id: true, name: "可发内链" },
      { id: false, name: "不可发内链" },
    ],
  },
  {
    key: "contactShow",
    label: "联系方式",
    staticOptions: [
      { id: true, name: "可发联系方式" },
      { id: false, name: "不可发联系方式" },
    ],
  },
];

const shortVideoFilterDefinitions = [
  { key: "platform", label: "平台类型", categoryId: 294, aliases: ["短视频平台", "平台类型", "所属平台", "平台"] },
  {
    key: "industry",
    label: "行业分类",
    staticOptions: [
      "剧情搞笑", "音乐", "美食", "随拍", "才艺技能", "汽车", "萌宠", "颜值达人", "财经投资", "母婴亲子",
      "情感", "生活", "影视娱乐", "艺术文化", "美妆", "测评", "游戏", "旅行", "运动健身", "时尚",
      "二次元", "教育培训", "舞蹈", "科技数码", "家居家装", "三农", "房产", "图文控", "园艺", "美女",
      "动物", "搞笑", "明星", "亲子", "摄影", "穿搭", "体育运动", "影视综艺", "男神", "旅游",
      "法律", "军事", "星座命理", "宗教", "历史", "科学", "才艺", "知识", "健康医疗", "综合",
      "电商物流", "商业",
    ].map((name) => ({ id: name, name })),
  },
  { key: "fans", label: "粉丝数", categoryId: 151, aliases: ["粉丝数", "粉丝"] },
  { key: "price", label: "合作价格", categoryId: 92, aliases: ["价格区间", "合作价格", "价格"] },
  {
    key: "gender",
    label: "基础信息",
    staticOptions: [
      { id: "男", name: "男" },
      { id: "女", name: "女" },
    ],
  },
  { key: "province", label: "所在省份", categoryId: 1, aliases: ["覆盖地区", "所属区域", "地区", "省份"] },
];

const xiaohongshuFilterDefinitions = [
  { key: "fans", label: "粉丝数", categoryId: 151, aliases: ["粉丝数", "粉丝"] },
  { key: "price", label: "合作价格", categoryId: 92, aliases: ["价格区间", "合作价格", "价格"] },
  { key: "province", label: "所在省份", categoryId: 1, aliases: ["覆盖地区", "所属区域", "地区", "省份"] },
];

const selectedMediaType = ref("news");
const mediaSearchInput = ref("");
const remarksSearchInput = ref("");
const mediaTotal = ref(0);
const mediaLoading = ref(false);
const normalMediaLoadingMore = ref(false);
const normalMediaLoadError = ref(false);
const normalMediaList = ref<any[]>([]);
const normalMediaPage = ref(1);
const normalMediaHasMore = ref(false);
let normalMediaRequestId = 0;
const submissionDialogShow = ref(false);
const submissionMediaRow = ref<any>(null);
const favoriteDialogShow = ref(false);
const favoriteMediaRow = ref<any>(null);
const favoriteGroups = ref<any[]>([]);
const favoriteGroupsLoading = ref(false);
const favoriteGroupFilter = ref<number | string | "all" | undefined>(undefined);
const favoriteFormGroup = ref<number | string | undefined>(undefined);
const favoriteLoading = ref(false);
const favoriteProviderMediaIds = ref<Array<number | string>>([]);
const favoritePendingProviderMediaIds = ref<Array<number | string>>([]);
let favoriteIdsRequestId = 0;
const normalCategories = ref<any[]>([]);
const xiaohongshuCategories = ref<any[]>([]);
const propertyOptions = ref<any[]>([]);
const normalCategoryChildren = ref<Record<string, any[]>>({});
type NormalFilterValue = number | string | boolean | undefined;
const normalFilterSelection = ref<Record<string, NormalFilterValue>>({});
const normalSortSelection = ref<Partial<Record<NormalSortBy, NormalSortOrder>>>({});
const hasNormalSortSelection = computed(() => Object.keys(normalSortSelection.value).length > 0);
const customPriceMin = ref<number | undefined>(undefined);
const customPriceMax = ref<number | undefined>(undefined);
const appliedCustomPriceMin = ref<number | undefined>(undefined);
const appliedCustomPriceMax = ref<number | undefined>(undefined);
const selfMediaFilterSelection = ref<Record<string, NormalFilterValue>>({});
const selfCustomPriceMin = ref<number | undefined>(undefined);
const selfCustomPriceMax = ref<number | undefined>(undefined);
const appliedSelfCustomPriceMin = ref<number | undefined>(undefined);
const appliedSelfCustomPriceMax = ref<number | undefined>(undefined);
const selfPriceSortOrder = ref<NormalSortOrder | undefined>(undefined);
const wechatMediaFilterSelection = ref<Record<string, NormalFilterValue>>({});
const wechatPriceField = ref<WechatPriceField>("price0");
const wechatPriceSortOrder = ref<NormalSortOrder | undefined>(undefined);
const weiboMediaFilterSelection = ref<Record<string, NormalFilterValue>>({});
const weiboPriceField = ref<WeiboPriceField>("price0");
const weiboPriceSortOrder = ref<NormalSortOrder | undefined>(undefined);
const shortVideoFilterSelection = ref<Record<string, NormalFilterValue>>({});
const shortVideoCustomFansMin = ref<number | undefined>(undefined);
const shortVideoCustomFansMax = ref<number | undefined>(undefined);
const appliedShortVideoCustomFansMin = ref<number | undefined>(undefined);
const appliedShortVideoCustomFansMax = ref<number | undefined>(undefined);
const shortVideoCustomPriceMin = ref<number | undefined>(undefined);
const shortVideoCustomPriceMax = ref<number | undefined>(undefined);
const appliedShortVideoCustomPriceMin = ref<number | undefined>(undefined);
const appliedShortVideoCustomPriceMax = ref<number | undefined>(undefined);
const shortVideoPriceSortOrder = ref<NormalSortOrder | undefined>(undefined);
const xiaohongshuIndustryType = ref<number | string | undefined>(undefined);
const xiaohongshuFilterSelection = ref<Record<string, NormalFilterValue>>({});
const xiaohongshuCustomFansMin = ref<number | undefined>(undefined);
const xiaohongshuCustomFansMax = ref<number | undefined>(undefined);
const appliedXiaohongshuCustomFansMin = ref<number | undefined>(undefined);
const appliedXiaohongshuCustomFansMax = ref<number | undefined>(undefined);
const xiaohongshuCustomPriceMin = ref<number | undefined>(undefined);
const xiaohongshuCustomPriceMax = ref<number | undefined>(undefined);
const appliedXiaohongshuCustomPriceMin = ref<number | undefined>(undefined);
const appliedXiaohongshuCustomPriceMax = ref<number | undefined>(undefined);
const xiaohongshuPriceType = ref<XiaohongshuPriceType>(1);
const xiaohongshuPriceSortOrder = ref<NormalSortOrder | undefined>(undefined);
const selectedPropertyId = ref<number | string | undefined>(undefined);
const filterLoading = ref(false);
const xiaohongshuCategoryLoaded = ref(false);
const scrollRef = ref<HTMLElement>();
const savedScrollTop = ref(0);

const currentMediaType = computed(() => mediaTypeOptions.find((item) => item.key === selectedMediaType.value) || mediaTypeOptions[0]);
const isWechatMedia = computed(() => selectedMediaType.value === "wechat");
const isLocalMedia = computed(() => ["news", "self", "wechat", "weibo"].includes(selectedMediaType.value));
const mediaSearchLabel = computed(() => {
  if (isLocalMedia.value) return "媒体名称";
  return isXiaohongshu.value || isShortVideo.value ? "账号名称" : "媒体 ID";
});
const mediaSearchPlaceholder = computed(() => {
  if (isLocalMedia.value) return "输入媒体名称后按 Enter 搜索";
  if (isXiaohongshu.value) return "输入小红书账号名称后按 Enter 搜索";
  return isShortVideo.value ? "输入短视频账号名称后按 Enter 搜索" : "输入媒体 ID 后按 Enter 搜索";
});
const hasCustomPrice = computed(() => appliedCustomPriceMin.value != null || appliedCustomPriceMax.value != null);
const hasCustomPriceDraft = computed(() => customPriceMin.value != null || customPriceMax.value != null);
const hasSelfCustomPrice = computed(() => appliedSelfCustomPriceMin.value != null || appliedSelfCustomPriceMax.value != null);
const hasSelfCustomPriceDraft = computed(() => selfCustomPriceMin.value != null || selfCustomPriceMax.value != null);
const hasShortVideoCustomFans = computed(() => appliedShortVideoCustomFansMin.value != null || appliedShortVideoCustomFansMax.value != null);
const hasShortVideoCustomFansDraft = computed(() => shortVideoCustomFansMin.value != null || shortVideoCustomFansMax.value != null);
const hasShortVideoCustomPrice = computed(() => appliedShortVideoCustomPriceMin.value != null || appliedShortVideoCustomPriceMax.value != null);
const hasShortVideoCustomPriceDraft = computed(() => shortVideoCustomPriceMin.value != null || shortVideoCustomPriceMax.value != null);
const hasXiaohongshuCustomFans = computed(() => appliedXiaohongshuCustomFansMin.value != null || appliedXiaohongshuCustomFansMax.value != null);
const hasXiaohongshuCustomFansDraft = computed(() => xiaohongshuCustomFansMin.value != null || xiaohongshuCustomFansMax.value != null);
const hasXiaohongshuCustomPrice = computed(() => appliedXiaohongshuCustomPriceMin.value != null || appliedXiaohongshuCustomPriceMax.value != null);
const hasXiaohongshuCustomPriceDraft = computed(() => xiaohongshuCustomPriceMin.value != null || xiaohongshuCustomPriceMax.value != null);
const isXiaohongshu = computed(() => selectedMediaType.value === "xiaohongshu");
const isShortVideo = computed(() => selectedMediaType.value === "shortVideo");
const facetsByCategory = ref<Record<string, Record<string, string[]>>>({});
const categoryIds: Record<string, number> = { news: 1, self: 2, wechat: 3, weibo: 4, xiaohongshu: 5, shortVideo: 6 };
const currentFacets = computed(() => facetsByCategory.value[selectedMediaType.value] || {});
function facetOptions(values: string[]) {
  return values.filter((value) => isCategoryLabel(value) && !/[,，|、]/.test(value))
    .map((id) => ({ id, name: id }));
}
const xiaohongshuIndustryOptions = computed(() => {
  const supplied = xiaohongshuCategories.value.filter((category) => Number(category?.Lv ?? category?.lv) === 1);
  return supplied.length ? supplied : facetOptions(facetsByCategory.value.xiaohongshu?.industry || []);
});
const xiaohongshuIndustryNames = computed(() => createOptionNameMap(xiaohongshuIndustryOptions.value));
const normalCategoryRoots = computed(() => normalCategories.value.filter((item) => !getOptionParentId(item)));
const buildFilterRows = (definitions: any[]) => definitions.map((definition) => {
  const root = normalCategoryRoots.value.find((item) => {
    if (definition.categoryId !== undefined) {
      return String(getOptionId(item)) === String(definition.categoryId);
    }
    return (definition.aliases || []).some((alias: string) => normalizeLabel(getOptionName(item)) === normalizeLabel(alias));
  });
  const rootId = root ? getOptionId(root) : undefined;
  const supplied = rootId !== undefined
    ? normalCategoryChildren.value[String(rootId)] || (Array.isArray(root?.children) ? root.children : [])
    : [];
  const namedOptions = supplied.filter((option: unknown) => isCategoryLabel(getOptionName(option)));
  const options = namedOptions.length ? namedOptions : definition.staticOptions ||
    facetOptions(currentFacets.value[definition.key] || []);
  return { ...definition, options };
}).filter((row) => row.options.length || row.key === "price" || row.key === "fans");
const normalFilterRows = computed(() => buildFilterRows(normalFilterDefinitions));
const selfMediaFilterRows = computed(() => buildFilterRows(selfMediaFilterDefinitions));
const wechatMediaFilterRows = computed(() => buildFilterRows(wechatMediaFilterDefinitions));
const weiboMediaFilterRows = computed(() => buildFilterRows(weiboMediaFilterDefinitions));
const shortVideoFilterRows = computed(() => buildFilterRows(shortVideoFilterDefinitions));
const shortVideoPlatformNames = computed(() => createOptionNameMap(
  shortVideoFilterRows.value.find((row) => row.key === "platform")?.options || [],
));
const shortVideoSelectedIndustry = computed(() => getShortVideoOptionName("industry") || "");
const xiaohongshuFilterRows = computed(() => buildFilterRows(xiaohongshuFilterDefinitions));
const visiblePropertyOptions = computed(() => {
  const propertyKey = currentMediaType.value.propertyKey;
  if (!propertyKey) return [];

  const namedOptions = propertyOptions.value.filter((item) => isCategoryLabel(getOptionName(item)));
  const visibleOptions = namedOptions.filter((item) => {
    if (!Object.prototype.hasOwnProperty.call(item, propertyKey)) return true;
    return Boolean(item[propertyKey]);
  });

  return visibleOptions;
});
const showPropertyOptions = computed(() => ["news", "self", "wechat", "weibo"].includes(selectedMediaType.value) && visiblePropertyOptions.value.length > 0);
const normalMediaTagNames = computed(() => {
  const getRowOptions = (key: string) => normalFilterRows.value.find((row) => row.key === key)?.options || [];
  return {
    channel: createOptionNameMap(getRowOptions("channel")),
    portal_type: createOptionNameMap(getRowOptions("portal")),
    area: createOptionNameMap(getRowOptions("region")),
    collection_type: createOptionNameMap(getRowOptions("inclusion")),
    platform: createOptionNameMap(selfMediaFilterRows.value.find((row) => row.key === "platform")?.options || []),
    industry: createOptionNameMap(selfMediaFilterRows.value.find((row) => row.key === "industry")?.options || []),
    property: createOptionNameMap(propertyOptions.value),
  };
});
const hasFilterOptions = computed(() => ["news", "self", "wechat", "weibo", "xiaohongshu", "shortVideo"]
  .includes(selectedMediaType.value));
function getFavoriteMediaType(): "normal" | "short_video" | "xiaohongshu" {
  if (currentMediaType.value.listType === "shortVideo") return "short_video";
  if (currentMediaType.value.listType === "xiaohongshu") return "xiaohongshu";
  return "normal";
}

function getProviderMediaId(row: any): number | string | undefined {
  if (isShortVideo.value) {
    const providerMediaId = row?.provider_media_id ?? row?.providerMediaId ?? row?.media_id ?? row?.mediaId ?? row?.id ?? row?.ID;
    return providerMediaId === undefined || providerMediaId === null || providerMediaId === "" ? undefined : providerMediaId;
  }

  const providerMediaId = Number(row?.provider_media_id);
  return Number.isFinite(providerMediaId) && providerMediaId > 0 ? providerMediaId : undefined;
}

function isFavorited(row: any) {
  const providerMediaId = getProviderMediaId(row);
  return providerMediaId !== undefined && favoriteProviderMediaIds.value.some((id) => String(id) === String(providerMediaId));
}

function setFavoritePending(providerMediaId: number | string, pending: boolean) {
  const currentIds = favoritePendingProviderMediaIds.value.filter((id) => String(id) !== String(providerMediaId));
  favoritePendingProviderMediaIds.value = pending ? [...currentIds, providerMediaId] : currentIds;
}

function getMediaInitial(name: any) {
  return name ? String(name).trim().slice(0, 1).toUpperCase() : "媒";
}

function getMediaName(row: any) {
  if (isShortVideo.value) {
    return row?.account_name ?? row?.accountName ?? row?.name ?? row?.media_name ?? row?.mediaName ?? row?.nickname ?? "未命名短视频账号";
  }
  return row?.account_name || row?.name || "未命名媒体";
}

function getMediaLogo(row: any) {
  if (isShortVideo.value) {
    return row?.logo_url ?? row?.logoUrl;
  }
  return row?.logo_url;
}

function formatMediaPrice(value: any) {
  const price = Number(value);
  if (value === undefined || value === null || value === "" || Number.isNaN(price)) return "-";
  return new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 2 }).format(price);
}

function getFavoriteMediaPrice(row: any) {
  if (isXiaohongshu.value) return row?.note_art_price;
  if (isShortVideo.value) {
    return row?.price ?? row?.price0 ?? row?.cooperation_price ?? row?.cooperationPrice ?? row?.quote ?? row?.video_price;
  }
  return row?.price0;
}

function unwrapResult(response: any) {
  const result = response?.result;
  if (result === undefined || result === null) return response;
  if (typeof result !== "string") return result;
  try {
    return JSON.parse(result);
  } catch {
    return {};
  }
}

function extractRows(response: any) {
  const result = unwrapResult(response);
  if (Array.isArray(result)) return result;
  if (Array.isArray(result?.data)) return result.data;
  if (Array.isArray(result?.rows)) return result.rows;
  return [];
}

function normalizeXiaohongshuCategories(categories: any[]) {
  return categories.map((category, index) => {
    if (typeof category === "string" || typeof category === "number") {
      return { id: String(category), name: String(category) };
    }

    const name = getOptionName(category);
    return {
      ...category,
      id: getOptionId(category) ?? name ?? index,
      name,
    };
  }).filter((category) => isCategoryLabel(category.name));
}

async function loadFavoriteProviderMediaIds(showError = true) {
  const mediaType = getFavoriteMediaType();
  const requestId = ++favoriteIdsRequestId;
  try {
    const { data: response } = await queryCemaMarketingFavoriteIds(mediaType);
    if (requestId !== favoriteIdsRequestId || mediaType !== getFavoriteMediaType()) return;
    favoriteProviderMediaIds.value = extractRows(response);
  } catch (error: any) {
    if (requestId !== favoriteIdsRequestId || mediaType !== getFavoriteMediaType()) return;
    if (showError) showToastFail(error?.err_msg || "获取收藏状态失败");
  }
}

async function loadFavoriteGroups(showError = true) {
  favoriteGroupsLoading.value = true;
  try {
    const { data: response } = await queryCemaMarketingFavoriteGroupList();
    favoriteGroups.value = extractRows(response);
  } catch (error: any) {
    if (showError) showToastFail(error?.err_msg || "获取收藏分组失败");
  } finally {
    favoriteGroupsLoading.value = false;
  }
}

function extractNormalMediaRows(response: any) {
  return Array.isArray(response?.result?.rows) ? response.result.rows : [];
}

function extractNormalMediaTotal(response: any) {
  return Number(response?.result?.total) || 0;
}

function extractShortVideoMediaRows(response: any) {
  const result = unwrapResult(response);
  if (Array.isArray(result)) return result;
  if (Array.isArray(result?.data)) return result.data;
  if (Array.isArray(result?.rows)) return result.rows;
  if (Array.isArray(result?.list)) return result.list;
  if (Array.isArray(result?.data?.rows)) return result.data.rows;
  if (Array.isArray(result?.data?.list)) return result.data.list;
  return [];
}

function extractShortVideoMediaTotal(response: any) {
  const result = unwrapResult(response);
  const value = result?.dataCount ?? result?.total ?? result?.count ?? result?.data?.total ?? result?.data?.count;
  const total = Number(value);
  return value === undefined || value === null || value === "" || !Number.isFinite(total) || total < 0
    ? undefined
    : total;
}

function extractTotal(response: any, rows: any[]) {
  const total = extractResponseTotal(response);
  return total ?? rows.length;
}

function extractResponseTotal(response: any) {
  const result = unwrapResult(response);
  const total = result?.dataCount ?? result?.total ?? result?.count ?? result?.data?.total ?? result?.data?.count;
  return total === undefined || total === null || total === "" ? undefined : Number(total) || 0;
}

function getOptionId(option: any) {
  return option?.id ?? option?.ID ?? option?.Id;
}

function getOptionName(option: any) {
  return option?.name ?? option?.Name ?? option?.title ?? option?.Title ?? String(getOptionId(option) ?? "");
}

function createOptionNameMap(options: any[]) {
  return options.reduce((names: Record<string, string>, option: any) => {
    const id = getOptionId(option);
    const name = getOptionName(option);
    if (id !== undefined && id !== null && isCategoryLabel(name)) names[String(id)] = name;
    return names;
  }, {});
}

function normalizeLabel(value: any) {
  return String(value ?? "").replace(/\\s/g, "").toLowerCase();
}

function getOptionParentId(option: any) {
  return option?.parent_id ?? option?.parentId ?? option?.level ?? option?.Level ?? option?.lv ?? option?.Lv ?? 0;
}

function hasNormalFilterSelection(key: string) {
  const value = normalFilterSelection.value[key];
  return value !== undefined && value !== null && value !== "";
}

function getNormalFilterOptions(key: string) {
  return normalFilterRows.value.find((row) => row.key === key)?.options || [];
}

function getNormalFilterOption(key: string) {
  const selectedId = normalFilterSelection.value[key];
  if (!hasNormalFilterSelection(key)) return undefined;

  return getNormalFilterOptions(key)
    .find((option: any) => String(getOptionId(option)) === String(selectedId));
}

function getNumericOptionId(key: string) {
  const optionId = getOptionId(getNormalFilterOption(key));
  const value = Number(optionId);
  return Number.isFinite(value) ? value : undefined;
}

function hasSelfFilterSelection(key: string) {
  const value = selfMediaFilterSelection.value[key];
  return value !== undefined && value !== null && value !== "";
}

function getSelfFilterOptions(key: string) {
  return selfMediaFilterRows.value.find((row) => row.key === key)?.options || [];
}

function getSelfFilterOption(key: string) {
  const selectedId = selfMediaFilterSelection.value[key];
  if (!hasSelfFilterSelection(key)) return undefined;

  return getSelfFilterOptions(key)
    .find((option: any) => String(getOptionId(option)) === String(selectedId));
}

function getSelfNumericOptionId(key: string) {
  const optionId = getOptionId(getSelfFilterOption(key));
  const value = Number(optionId);
  return Number.isFinite(value) ? value : undefined;
}

function getSelfStringOptionId(key: string) {
  const optionId = getOptionId(getSelfFilterOption(key));
  return optionId === undefined || optionId === null || optionId === "" ? undefined : String(optionId);
}

function hasWechatMediaFilterSelection(key: string) {
  const value = wechatMediaFilterSelection.value[key];
  return value !== undefined && value !== null && value !== "";
}

function getWechatMediaFilterOptions(key: string) {
  return wechatMediaFilterRows.value.find((row) => row.key === key)?.options || [];
}

function getWechatMediaFilterOption(key: string) {
  const selectedId = wechatMediaFilterSelection.value[key];
  if (!hasWechatMediaFilterSelection(key)) return undefined;

  return getWechatMediaFilterOptions(key)
    .find((option: any) => String(getOptionId(option)) === String(selectedId));
}

function getWechatNumericOptionId(key: string) {
  const optionId = getOptionId(getWechatMediaFilterOption(key));
  const value = Number(optionId);
  return Number.isFinite(value) ? value : undefined;
}

function getWechatStringOptionId(key: string) {
  const optionId = getOptionId(getWechatMediaFilterOption(key));
  return optionId === undefined || optionId === null || optionId === "" ? undefined : String(optionId);
}

function hasWeiboMediaFilterSelection(key: string) {
  const value = weiboMediaFilterSelection.value[key];
  return value !== undefined && value !== null && value !== "";
}

function getWeiboMediaFilterOptions(key: string) {
  return weiboMediaFilterRows.value.find((row) => row.key === key)?.options || [];
}

function getWeiboMediaFilterOption(key: string) {
  const selectedId = weiboMediaFilterSelection.value[key];
  if (!hasWeiboMediaFilterSelection(key)) return undefined;

  return getWeiboMediaFilterOptions(key)
    .find((option: any) => String(getOptionId(option)) === String(selectedId));
}

function getWeiboNumericOptionId(key: string) {
  const optionId = getOptionId(getWeiboMediaFilterOption(key));
  const value = Number(optionId);
  return Number.isFinite(value) ? value : undefined;
}

function getWeiboStringOptionId(key: string) {
  const optionId = getOptionId(getWeiboMediaFilterOption(key));
  return optionId === undefined || optionId === null || optionId === "" ? undefined : String(optionId);
}

function hasShortVideoFilterSelection(key: string) {
  const value = shortVideoFilterSelection.value[key];
  return value !== undefined && value !== null && value !== "";
}

function getShortVideoFilterOptions(key: string) {
  return shortVideoFilterRows.value.find((row) => row.key === key)?.options || [];
}

function getShortVideoFilterOption(key: string) {
  const selectedId = shortVideoFilterSelection.value[key];
  if (!hasShortVideoFilterSelection(key)) return undefined;

  return getShortVideoFilterOptions(key)
    .find((option: any) => String(getOptionId(option)) === String(selectedId));
}

function getShortVideoStringOptionId(key: string) {
  const optionId = getOptionId(getShortVideoFilterOption(key));
  return optionId === undefined || optionId === null || optionId === "" ? undefined : String(optionId);
}

function getShortVideoOptionName(key: string) {
  const option = getShortVideoFilterOption(key);
  return option ? getOptionName(option) : undefined;
}

function getShortVideoCustomFansRange() {
  return getPriceRange(appliedShortVideoCustomFansMin.value, appliedShortVideoCustomFansMax.value);
}

function getShortVideoCustomFansDraftRange() {
  return getPriceRange(shortVideoCustomFansMin.value, shortVideoCustomFansMax.value);
}

function getShortVideoCustomPriceRange() {
  return getPriceRange(appliedShortVideoCustomPriceMin.value, appliedShortVideoCustomPriceMax.value);
}

function getShortVideoCustomPriceDraftRange() {
  return getPriceRange(shortVideoCustomPriceMin.value, shortVideoCustomPriceMax.value);
}

function hasXiaohongshuFilterSelection(key: string) {
  const value = xiaohongshuFilterSelection.value[key];
  return value !== undefined && value !== null && value !== "";
}

function getXiaohongshuFilterOptions(key: string) {
  return xiaohongshuFilterRows.value.find((row) => row.key === key)?.options || [];
}

function getXiaohongshuFilterOption(key: string) {
  const selectedId = xiaohongshuFilterSelection.value[key];
  if (!hasXiaohongshuFilterSelection(key)) return undefined;

  return getXiaohongshuFilterOptions(key)
    .find((option: any) => String(getOptionId(option)) === String(selectedId));
}

function getXiaohongshuOptionName(key: string) {
  const option = getXiaohongshuFilterOption(key);
  return option ? getOptionName(option) : undefined;
}

function getXiaohongshuCustomFansRange() {
  return getPriceRange(appliedXiaohongshuCustomFansMin.value, appliedXiaohongshuCustomFansMax.value);
}

function getXiaohongshuCustomFansDraftRange() {
  return getPriceRange(xiaohongshuCustomFansMin.value, xiaohongshuCustomFansMax.value);
}

function getXiaohongshuCustomPriceRange() {
  return getPriceRange(appliedXiaohongshuCustomPriceMin.value, appliedXiaohongshuCustomPriceMax.value);
}

function getXiaohongshuCustomPriceDraftRange() {
  return getPriceRange(xiaohongshuCustomPriceMin.value, xiaohongshuCustomPriceMax.value);
}

function parseAudienceRange(label: string) {
  const value = String(label || "").replace(/\s/g, "").replace(/[，,]/g, "");
  const matches = [...value.matchAll(/(\d+(?:\.\d+)?)([万wW亿千kK]?)/g)];
  if (!matches.length) return {};

  const getMultiplier = (unit: string) => {
    if (unit === "亿") return 100000000;
    if (unit === "万" || unit.toLowerCase() === "w") return 10000;
    if (unit === "千" || unit.toLowerCase() === "k") return 1000;
    return 1;
  };
  const fallbackMultiplier = getMultiplier(matches.find((match) => match[2])?.[2] || "");
  const counts = matches.map((match) => {
    const amount = Number(match[1]);
    const multiplier = getMultiplier(match[2]) || fallbackMultiplier;
    return Number.isFinite(amount) ? Math.round(amount * multiplier) : undefined;
  }).filter((count): count is number => count !== undefined);
  if (!counts.length) return {};

  if (/(以下|以内|及以下|不超过)/.test(value)) return { max: counts[0] };
  if (/(以上|及以上|起)/.test(value)) return { min: counts[0] };
  if (counts.length >= 2 && /(-|~|～|至|到)/.test(value)) {
    const [min, max] = counts;
    return min <= max ? { min, max } : {};
  }
  return {};
}

function normalizeCustomPrice(value: any) {
  if (value === undefined || value === null || value === "") return undefined;

  const price = Number(value);
  return Number.isFinite(price) && price >= 0 ? price : undefined;
}

function getPriceRange(priceMinValue: any, priceMaxValue: any) {
  const priceMin = normalizeCustomPrice(priceMinValue);
  const priceMax = normalizeCustomPrice(priceMaxValue);
  return {
    priceMin,
    priceMax,
    hasValue: priceMin !== undefined || priceMax !== undefined,
    isValid: priceMin === undefined || priceMax === undefined || priceMin <= priceMax,
  };
}

function getCustomPriceRange() {
  return getPriceRange(appliedCustomPriceMin.value, appliedCustomPriceMax.value);
}

function getCustomPriceDraftRange() {
  return getPriceRange(customPriceMin.value, customPriceMax.value);
}

function getSelfCustomPriceRange() {
  return getPriceRange(appliedSelfCustomPriceMin.value, appliedSelfCustomPriceMax.value);
}

function getSelfCustomPriceDraftRange() {
  return getPriceRange(selfCustomPriceMin.value, selfCustomPriceMax.value);
}

function formatCustomPriceRange() {
  const { priceMin, priceMax } = getCustomPriceRange();
  if (priceMin !== undefined && priceMax !== undefined) return `${priceMin}-${priceMax} 元`;
  if (priceMin !== undefined) return `${priceMin} 元以上`;
  if (priceMax !== undefined) return `${priceMax} 元以下`;
  return "";
}

function parsePriceRange(label: string) {
  const value = String(label || "")
    .replace(/\s/g, "")
    .replace(/[￥¥,，]/g, "");
  const numberPattern = "(\\d+(?:\\.\\d+)?)";
  const rangeMatch = value.match(new RegExp(`${numberPattern}(?:元)?(?:-|~|～|至|到)${numberPattern}(?:元)?`));
  if (rangeMatch) {
    const priceMin = Number(rangeMatch[1]);
    const priceMax = Number(rangeMatch[2]);
    return Number.isFinite(priceMin) && Number.isFinite(priceMax) && priceMin <= priceMax
      ? { priceMin, priceMax }
      : {};
  }

  const maxMatch = value.match(new RegExp(`${numberPattern}(?:元)?(?:以下|以内|及以下|不超过)`));
  if (maxMatch) {
    const priceMax = Number(maxMatch[1]);
    return Number.isFinite(priceMax) && priceMax >= 0 ? { priceMax } : {};
  }

  const minMatch = value.match(new RegExp(`${numberPattern}(?:元)?(?:以上|及以上|起)`));
  if (minMatch) {
    const priceMin = Number(minMatch[1]);
    return Number.isFinite(priceMin) && priceMin >= 0 ? { priceMin } : {};
  }

  return {};
}

function buildNormalMediaQueryParams() {
  const params: Record<string, any> = { page: normalMediaPage.value, category_id: 1 };
  const portalType = getNumericOptionId("portal");
  const area = getNumericOptionId("region");
  const collectionType = getNumericOptionId("inclusion");
  const channel = getOptionId(getNormalFilterOption("channel"));
  const propertyId = Number(selectedPropertyId.value);
  const priceLabel = getOptionName(getNormalFilterOption("price"));
  const name = mediaSearchInput.value.trim();
  const remarks = remarksSearchInput.value.trim();
  const nLink = normalFilterSelection.value.nLink;
  const contactShow = normalFilterSelection.value.contactShow;

  if (portalType !== undefined) params.portal_type = portalType;
  if (channel !== undefined) params.channel = channel;
  if (area !== undefined) params.area = area;
  if (collectionType !== undefined) params.collection_type = collectionType;
  if (Number.isFinite(propertyId) && propertyId > 0) params.property_id = propertyId;
  if (name) params.name = name;
  if (remarks) params.remarks = remarks;
  if (typeof nLink === "boolean") params.n_link = nLink;
  if (typeof contactShow === "boolean") params.contact_show = contactShow;
  if (favoriteGroupFilter.value === "all") {
    params.favorite_group_id = 0;
  } else {
    const favoriteGroupId = Number(favoriteGroupFilter.value);
    if (Number.isFinite(favoriteGroupId) && favoriteGroupId > 0) params.favorite_group_id = favoriteGroupId;
  }
  const sorts = normalSortOptions
    .map(({ key }) => {
      const direction = normalSortSelection.value[key];
      return direction ? `${key}:${direction}` : undefined;
    })
    .filter((item): item is string => Boolean(item))
    .join(",");
  if (sorts) params.sorts = sorts;

  const customPriceRange = getCustomPriceRange();
  if (customPriceRange.hasValue && !customPriceRange.isValid) return params;

  const { priceMin, priceMax } = customPriceRange.hasValue
    ? customPriceRange
    : parsePriceRange(priceLabel);
  if (priceMin !== undefined) params.price_min = priceMin;
  if (priceMax !== undefined) params.price_max = priceMax;

  return params;
}

function buildSelfMediaQueryParams() {
  const params: Record<string, any> = { page: normalMediaPage.value, category_id: 2 };
  const platform = getSelfStringOptionId("platform");
  const industryType = getSelfStringOptionId("industry");
  const area = getSelfNumericOptionId("region");
  const fansRange = parseAudienceRange(getOptionName(getSelfFilterOption("fans")));
  const readingRange = parseAudienceRange(getOptionName(getSelfFilterOption("reading")));
  const propertyId = Number(selectedPropertyId.value);
  const priceLabel = getOptionName(getSelfFilterOption("price"));
  const name = mediaSearchInput.value.trim();
  const remarks = remarksSearchInput.value.trim();
  const nLink = selfMediaFilterSelection.value.nLink;
  const contactShow = selfMediaFilterSelection.value.contactShow;
  const official = selfMediaFilterSelection.value.official;
  const selfVRZMap: Record<string, number> = { yellowV: 1, blueV: 2, redV: 3 };
  const selfVRZ = selfVRZMap[String(selfMediaFilterSelection.value.certification)];

  if (platform) params.channel = platform;
  if (industryType) params.industry_type = industryType;
  if (area !== undefined) params.area = area;
  if (fansRange.min !== undefined) params.fans_min = fansRange.min;
  if (fansRange.max !== undefined) params.fans_max = fansRange.max;
  if (readingRange.min !== undefined) params.reading_min = readingRange.min;
  if (readingRange.max !== undefined) params.reading_max = readingRange.max;
  if (Number.isFinite(propertyId) && propertyId > 0) params.property_id = propertyId;
  if (name) params.name = name;
  if (remarks) params.remarks = remarks;
  if (typeof nLink === "boolean") params.n_link = nLink;
  if (typeof contactShow === "boolean") params.contact_show = contactShow;
  if (official === "official") params.official = true;
  if (official === "nonOfficial") params.official = false;
  if (selfVRZ !== undefined) params.self_vrz = selfVRZ;
  if (favoriteGroupFilter.value === "all") {
    params.favorite_group_id = 0;
  } else {
    const favoriteGroupId = Number(favoriteGroupFilter.value);
    if (Number.isFinite(favoriteGroupId) && favoriteGroupId > 0) params.favorite_group_id = favoriteGroupId;
  }
  if (selfPriceSortOrder.value) params.sorts = `price:${selfPriceSortOrder.value}`;

  const customPriceRange = getSelfCustomPriceRange();
  if (customPriceRange.hasValue && !customPriceRange.isValid) return params;

  const { priceMin, priceMax } = customPriceRange.hasValue
    ? customPriceRange
    : parsePriceRange(priceLabel);
  if (priceMin !== undefined) params.price_min = priceMin;
  if (priceMax !== undefined) params.price_max = priceMax;

  return params;
}

function buildWechatMediaQueryParams() {
  const params: Record<string, any> = {
    page: normalMediaPage.value,
    category_id: 3,
    price_field: wechatPriceField.value,
  };
  const industryType = getWechatStringOptionId("industry");
  const area = getWechatNumericOptionId("region");
  const fansRange = parseAudienceRange(getOptionName(getWechatMediaFilterOption("referenceFans")));
  const readingRange = parseAudienceRange(getOptionName(getWechatMediaFilterOption("referenceReading")));
  const propertyId = Number(selectedPropertyId.value);
  const headlinePriceRange = parsePriceRange(getOptionName(getWechatMediaFilterOption("headlinePrice")));
  const name = mediaSearchInput.value.trim();
  const remarks = remarksSearchInput.value.trim();
  const nLink = wechatMediaFilterSelection.value.nLink;
  const contactShow = wechatMediaFilterSelection.value.contactShow;
  const official = wechatMediaFilterSelection.value.official;

  if (industryType) params.industry_type = industryType;
  if (area !== undefined) params.area = area;
  if (fansRange.min !== undefined) params.fans_min = fansRange.min;
  if (fansRange.max !== undefined) params.fans_max = fansRange.max;
  if (readingRange.min !== undefined) params.reading_min = readingRange.min;
  if (readingRange.max !== undefined) params.reading_max = readingRange.max;
  if (Number.isFinite(propertyId) && propertyId > 0) params.property_id = propertyId;
  if (headlinePriceRange.priceMin !== undefined) params.price_min = headlinePriceRange.priceMin;
  if (headlinePriceRange.priceMax !== undefined) params.price_max = headlinePriceRange.priceMax;
  if (name) params.name = name;
  if (remarks) params.remarks = remarks;
  if (typeof nLink === "boolean") params.n_link = nLink;
  if (typeof contactShow === "boolean") params.contact_show = contactShow;
  if (official === "official") params.official = true;
  if (official === "nonOfficial") params.official = false;
  if (favoriteGroupFilter.value === "all") {
    params.favorite_group_id = 0;
  } else {
    const favoriteGroupId = Number(favoriteGroupFilter.value);
    if (Number.isFinite(favoriteGroupId) && favoriteGroupId > 0) params.favorite_group_id = favoriteGroupId;
  }
  if (wechatPriceSortOrder.value) params.sorts = `price:${wechatPriceSortOrder.value}`;

  return params;
}

function buildWeiboMediaQueryParams() {
  const params: Record<string, any> = {
    page: normalMediaPage.value,
    category_id: 4,
    price_field: weiboPriceField.value,
  };
  const industryType = getWeiboStringOptionId("industry");
  const area = getWeiboNumericOptionId("region");
  const fansRange = parseAudienceRange(getOptionName(getWeiboMediaFilterOption("fans")));
  const propertyId = Number(selectedPropertyId.value);
  const priceRange = parsePriceRange(getOptionName(getWeiboMediaFilterOption("price")));
  const name = mediaSearchInput.value.trim();
  const remarks = remarksSearchInput.value.trim();
  const nLink = weiboMediaFilterSelection.value.nLink;
  const contactShow = weiboMediaFilterSelection.value.contactShow;
  const official = weiboMediaFilterSelection.value.official;
  const selfVRZMap: Record<string, number> = {
    unverified: 0,
    blueV: 2,
    yellowV: 1,
    orangeV: 3,
  };
  const selfVRZ = selfVRZMap[String(weiboMediaFilterSelection.value.certification)];

  if (industryType) params.industry_type = industryType;
  if (area !== undefined) params.area = area;
  if (fansRange.min !== undefined) params.fans_min = fansRange.min;
  if (fansRange.max !== undefined) params.fans_max = fansRange.max;
  if (Number.isFinite(propertyId) && propertyId > 0) params.property_id = propertyId;
  if (priceRange.priceMin !== undefined) params.price_min = priceRange.priceMin;
  if (priceRange.priceMax !== undefined) params.price_max = priceRange.priceMax;
  if (name) params.name = name;
  if (remarks) params.remarks = remarks;
  if (typeof nLink === "boolean") params.n_link = nLink;
  if (typeof contactShow === "boolean") params.contact_show = contactShow;
  if (official === "official") params.official = true;
  if (official === "nonOfficial") params.official = false;
  if (selfVRZ !== undefined) params.self_vrz = selfVRZ;
  if (favoriteGroupFilter.value === "all") {
    params.favorite_group_id = 0;
  } else {
    const favoriteGroupId = Number(favoriteGroupFilter.value);
    if (Number.isFinite(favoriteGroupId) && favoriteGroupId > 0) {
      params.favorite_group_id = favoriteGroupId;
    }
  }
  if (weiboPriceSortOrder.value) params.sorts = `price:${weiboPriceSortOrder.value}`;

  return params;
}

function buildShortVideoQueryParams() {
  const params: Record<string, any> = {
    page: normalMediaPage.value,
    page_size: 20,
    category_id: 1,
    no_total: false,
  };
  const customFansRange = getShortVideoCustomFansRange();
  const customPriceRange = getShortVideoCustomPriceRange();
  const presetFansRange = parseAudienceRange(getShortVideoOptionName("fans") || "");
  const presetPriceRange = parsePriceRange(getShortVideoOptionName("price") || "");
  const fansRange = customFansRange.hasValue
    ? { min: customFansRange.priceMin, max: customFansRange.priceMax }
    : presetFansRange;
  const priceRange = customPriceRange.hasValue
    ? { priceMin: customPriceRange.priceMin, priceMax: customPriceRange.priceMax }
    : presetPriceRange;
  const platform = getShortVideoStringOptionId("platform");
  const industryType = getShortVideoStringOptionId("industry");
  const sex = getShortVideoStringOptionId("gender");
  const province = getShortVideoOptionName("province");
  const name = mediaSearchInput.value.trim();
  const remarks = remarksSearchInput.value.trim();

  if (platform) params.channel = platform;
  if (industryType) params.industry_type = industryType;
  if (fansRange.min !== undefined) params.fans_min = fansRange.min;
  if (fansRange.max !== undefined) params.fans_max = fansRange.max;
  if (priceRange.priceMin !== undefined) params.price_min = priceRange.priceMin;
  if (priceRange.priceMax !== undefined) params.price_max = priceRange.priceMax;
  if (sex) params.sex = sex;
  if (province) params.province = province;
  if (name) params.name = name;
  if (remarks) params.remarks = remarks;
  if (favoriteGroupFilter.value === "all") {
    params.favorite_group_id = 0;
  } else {
    const favoriteGroupId = Number(favoriteGroupFilter.value);
    if (Number.isFinite(favoriteGroupId) && favoriteGroupId > 0) params.favorite_group_id = favoriteGroupId;
  }
  if (shortVideoPriceSortOrder.value) params.sort_order = shortVideoPriceSortOrder.value;

  return params;
}

function buildXiaohongshuQueryParams() {
  const params: Record<string, any> = { page: normalMediaPage.value, page_size: 20 };
  const customFansRange = getXiaohongshuCustomFansRange();
  const customPriceRange = getXiaohongshuCustomPriceRange();
  const presetFansRange = parseAudienceRange(getXiaohongshuOptionName("fans") || "");
  const presetPriceRange = parsePriceRange(getXiaohongshuOptionName("price") || "");
  const fansRange = customFansRange.hasValue
    ? { min: customFansRange.priceMin, max: customFansRange.priceMax }
    : presetFansRange;
  const priceRange = customPriceRange.hasValue
    ? { priceMin: customPriceRange.priceMin, priceMax: customPriceRange.priceMax }
    : presetPriceRange;
  const province = getXiaohongshuOptionName("province");
  const name = mediaSearchInput.value.trim();
  const remarks = remarksSearchInput.value.trim();

  if (xiaohongshuIndustryType.value) params.industry_type = xiaohongshuIndustryType.value;
  if (fansRange.min !== undefined) params.fans_min = fansRange.min;
  if (fansRange.max !== undefined) params.fans_max = fansRange.max;
  if (province) params.province = province;
  if (priceRange.priceMin !== undefined) params.price_min = priceRange.priceMin;
  if (priceRange.priceMax !== undefined) params.price_max = priceRange.priceMax;
  if (name) params.name = name;
  if (remarks) params.remarks = remarks;
  if (favoriteGroupFilter.value === "all") {
    params.favorite_group_id = 0;
  } else {
    const favoriteGroupId = Number(favoriteGroupFilter.value);
    if (Number.isFinite(favoriteGroupId) && favoriteGroupId > 0) params.favorite_group_id = favoriteGroupId;
  }
  if (priceRange.priceMin !== undefined || priceRange.priceMax !== undefined || xiaohongshuPriceSortOrder.value) {
    params.price_type = xiaohongshuPriceType.value;
  }
  if (xiaohongshuPriceSortOrder.value) params.sort_order = xiaohongshuPriceSortOrder.value;

  return params;
}

const handleMediaTypeChange = async (type: string) => {
  if (selectedMediaType.value === type) return;
  normalMediaRequestId += 1;
  selectedMediaType.value = type;
  mediaSearchInput.value = "";
  remarksSearchInput.value = "";
  favoriteGroupFilter.value = undefined;
  favoriteProviderMediaIds.value = [];
  favoritePendingProviderMediaIds.value = [];
  loadFavoriteProviderMediaIds();
  normalFilterSelection.value = {};
  normalSortSelection.value = {};
  customPriceMin.value = undefined;
  customPriceMax.value = undefined;
  appliedCustomPriceMin.value = undefined;
  appliedCustomPriceMax.value = undefined;
  selfMediaFilterSelection.value = {};
  selfCustomPriceMin.value = undefined;
  selfCustomPriceMax.value = undefined;
  appliedSelfCustomPriceMin.value = undefined;
  appliedSelfCustomPriceMax.value = undefined;
  selfPriceSortOrder.value = undefined;
  wechatMediaFilterSelection.value = {};
  wechatPriceField.value = "price0";
  wechatPriceSortOrder.value = undefined;
  weiboMediaFilterSelection.value = {};
  weiboPriceField.value = "price0";
  weiboPriceSortOrder.value = undefined;
  shortVideoFilterSelection.value = {};
  shortVideoCustomFansMin.value = undefined;
  shortVideoCustomFansMax.value = undefined;
  appliedShortVideoCustomFansMin.value = undefined;
  appliedShortVideoCustomFansMax.value = undefined;
  shortVideoCustomPriceMin.value = undefined;
  shortVideoCustomPriceMax.value = undefined;
  appliedShortVideoCustomPriceMin.value = undefined;
  appliedShortVideoCustomPriceMax.value = undefined;
  shortVideoPriceSortOrder.value = undefined;
  xiaohongshuIndustryType.value = undefined;
  xiaohongshuFilterSelection.value = {};
  xiaohongshuCustomFansMin.value = undefined;
  xiaohongshuCustomFansMax.value = undefined;
  appliedXiaohongshuCustomFansMin.value = undefined;
  appliedXiaohongshuCustomFansMax.value = undefined;
  xiaohongshuCustomPriceMin.value = undefined;
  xiaohongshuCustomPriceMax.value = undefined;
  appliedXiaohongshuCustomPriceMin.value = undefined;
  appliedXiaohongshuCustomPriceMax.value = undefined;
  xiaohongshuPriceType.value = 1;
  xiaohongshuPriceSortOrder.value = undefined;
  selectedPropertyId.value = undefined;
  normalMediaPage.value = 1;
  normalMediaList.value = [];
  normalMediaHasMore.value = false;
  normalMediaLoadError.value = false;
  await loadTypeFilterData();
  queryMediaData();
};

const handleNormalFilterSelect = (key: string, optionId: NormalFilterValue) => {
  normalFilterSelection.value[key] = optionId;
  if (key === "price") {
    customPriceMin.value = undefined;
    customPriceMax.value = undefined;
    appliedCustomPriceMin.value = undefined;
    appliedCustomPriceMax.value = undefined;
  }
  if (key === "geo") return;

  resetNormalMediaPagination();
  queryMediaData();
};

const handleCustomPriceChange = () => {
  const customPriceRange = getCustomPriceDraftRange();
  if (!customPriceRange.isValid) {
    showToastFail("最低价不能大于最高价");
    return;
  }

  normalFilterSelection.value.price = undefined;
  appliedCustomPriceMin.value = customPriceRange.priceMin;
  appliedCustomPriceMax.value = customPriceRange.priceMax;
  resetNormalMediaPagination();
  queryMediaData();
};

const handleNormalPropertySelect = (optionId: number | string | undefined) => {
  selectedPropertyId.value = optionId;
  resetNormalMediaPagination();
  queryMediaData();
};

const getNormalSortTitle = (sortBy: NormalSortBy, label: string) => {
  const direction = normalSortSelection.value[sortBy];
  if (!direction) return `按${label}升序排序`;
  return direction === "asc"
    ? `当前按${label}升序排序，再次点击切换为降序`
    : `当前按${label}降序排序，再次点击切换为升序`;
};

const handleNormalSortReset = () => {
  if (!hasNormalSortSelection.value) return;
  normalSortSelection.value = {};
  resetNormalMediaPagination();
  queryMediaData();
};

const handleNormalSortLabelClick = (sortBy: NormalSortBy) => {
  const sortOrder: NormalSortOrder = normalSortSelection.value[sortBy] === "asc" ? "desc" : "asc";
  normalSortSelection.value = {
    ...normalSortSelection.value,
    [sortBy]: sortOrder,
  };
  resetNormalMediaPagination();
  queryMediaData();
};

const handleFavoriteGroupFilterSelect = (groupId: number | string | "all" | undefined) => {
  if (String(favoriteGroupFilter.value) === String(groupId)) return;
  favoriteGroupFilter.value = groupId;
  resetNormalMediaPagination();
  queryMediaData();
};

const handleSelfMediaFilterSelect = (key: string, optionId: NormalFilterValue) => {
  selfMediaFilterSelection.value[key] = optionId;
  if (key === "price") {
    selfCustomPriceMin.value = undefined;
    selfCustomPriceMax.value = undefined;
    appliedSelfCustomPriceMin.value = undefined;
    appliedSelfCustomPriceMax.value = undefined;
  }
  resetNormalMediaPagination();
  queryMediaData();
};

const handleSelfCustomPriceChange = () => {
  const customPriceRange = getSelfCustomPriceDraftRange();
  if (!customPriceRange.isValid) {
    showToastFail("最低价不能大于最高价");
    return;
  }

  selfMediaFilterSelection.value.price = undefined;
  appliedSelfCustomPriceMin.value = customPriceRange.priceMin;
  appliedSelfCustomPriceMax.value = customPriceRange.priceMax;
  resetNormalMediaPagination();
  queryMediaData();
};

const handleSelfPropertySelect = (optionId: number | string | undefined) => {
  selectedPropertyId.value = optionId;
  resetNormalMediaPagination();
  queryMediaData();
};

const getSelfPriceSortTitle = computed(() => {
  if (!selfPriceSortOrder.value) return "按价格升序排序";
  return selfPriceSortOrder.value === "asc"
    ? "当前按价格升序排序，再次点击切换为降序"
    : "当前按价格降序排序，再次点击切换为升序";
});

const handleSelfPriceSortReset = () => {
  if (!selfPriceSortOrder.value) return;
  selfPriceSortOrder.value = undefined;
  resetNormalMediaPagination();
  queryMediaData();
};

const handleSelfPriceSortClick = () => {
  selfPriceSortOrder.value = selfPriceSortOrder.value === "asc" ? "desc" : "asc";
  resetNormalMediaPagination();
  queryMediaData();
};

const handleWechatMediaFilterSelect = (key: string, optionId: NormalFilterValue) => {
  wechatMediaFilterSelection.value[key] = optionId;
  resetNormalMediaPagination();
  queryMediaData();
};

const handleWechatPriceFieldSelect = (priceField: WechatPriceField) => {
  if (wechatPriceField.value === priceField) return;
  wechatPriceField.value = priceField;
  resetNormalMediaPagination();
  queryMediaData();
};

const handleWechatPropertySelect = (optionId: number | string | undefined) => {
  selectedPropertyId.value = optionId;
  resetNormalMediaPagination();
  queryMediaData();
};

const getWechatPriceSortTitle = computed(() => {
  if (!wechatPriceSortOrder.value) return "按价格升序排序";
  return wechatPriceSortOrder.value === "asc"
    ? "当前按价格升序排序，再次点击切换为降序"
    : "当前按价格降序排序，再次点击切换为升序";
});

const handleWechatPriceSortReset = () => {
  if (!wechatPriceSortOrder.value) return;
  wechatPriceSortOrder.value = undefined;
  resetNormalMediaPagination();
  queryMediaData();
};

const handleWechatPriceSortClick = () => {
  wechatPriceSortOrder.value = wechatPriceSortOrder.value === "asc" ? "desc" : "asc";
  resetNormalMediaPagination();
  queryMediaData();
};

const handleWeiboMediaFilterSelect = (key: string, optionId: NormalFilterValue) => {
  weiboMediaFilterSelection.value[key] = optionId;
  resetNormalMediaPagination();
  queryMediaData();
};

const handleWeiboPriceFieldSelect = (priceField: WeiboPriceField) => {
  if (weiboPriceField.value === priceField) return;
  weiboPriceField.value = priceField;
  resetNormalMediaPagination();
  queryMediaData();
};

const handleWeiboPropertySelect = (optionId: number | string | undefined) => {
  selectedPropertyId.value = optionId;
  resetNormalMediaPagination();
  queryMediaData();
};

const getWeiboPriceSortTitle = computed(() => {
  if (!weiboPriceSortOrder.value) return "按价格升序排序";
  return weiboPriceSortOrder.value === "asc"
    ? "当前按价格升序排序，再次点击切换为降序"
    : "当前按价格降序排序，再次点击切换为升序";
});

const handleWeiboPriceSortReset = () => {
  if (!weiboPriceSortOrder.value) return;
  weiboPriceSortOrder.value = undefined;
  resetNormalMediaPagination();
  queryMediaData();
};

const handleWeiboPriceSortClick = () => {
  weiboPriceSortOrder.value = weiboPriceSortOrder.value === "asc" ? "desc" : "asc";
  resetNormalMediaPagination();
  queryMediaData();
};

const handleShortVideoFilterSelect = (key: string, optionId: NormalFilterValue) => {
  shortVideoFilterSelection.value[key] = optionId;
  if (key === "fans") {
    shortVideoCustomFansMin.value = undefined;
    shortVideoCustomFansMax.value = undefined;
    appliedShortVideoCustomFansMin.value = undefined;
    appliedShortVideoCustomFansMax.value = undefined;
  }
  if (key === "price") {
    shortVideoCustomPriceMin.value = undefined;
    shortVideoCustomPriceMax.value = undefined;
    appliedShortVideoCustomPriceMin.value = undefined;
    appliedShortVideoCustomPriceMax.value = undefined;
  }
  resetNormalMediaPagination();
  queryMediaData();
};

const handleShortVideoCustomFansChange = () => {
  const fansRange = getShortVideoCustomFansDraftRange();
  if (!fansRange.isValid) {
    showToastFail("最低粉丝数不能大于最高粉丝数");
    return;
  }

  shortVideoFilterSelection.value.fans = undefined;
  appliedShortVideoCustomFansMin.value = fansRange.priceMin;
  appliedShortVideoCustomFansMax.value = fansRange.priceMax;
  resetNormalMediaPagination();
  queryMediaData();
};

const handleShortVideoCustomPriceChange = () => {
  const priceRange = getShortVideoCustomPriceDraftRange();
  if (!priceRange.isValid) {
    showToastFail("最低价不能大于最高价");
    return;
  }

  shortVideoFilterSelection.value.price = undefined;
  appliedShortVideoCustomPriceMin.value = priceRange.priceMin;
  appliedShortVideoCustomPriceMax.value = priceRange.priceMax;
  resetNormalMediaPagination();
  queryMediaData();
};

const getShortVideoPriceSortTitle = computed(() => {
  if (!shortVideoPriceSortOrder.value) return "按价格升序排序";
  return shortVideoPriceSortOrder.value === "asc"
    ? "当前按价格升序排序，再次点击切换为降序"
    : "当前按价格降序排序，再次点击切换为升序";
});

const handleShortVideoPriceSortReset = () => {
  if (!shortVideoPriceSortOrder.value) return;
  shortVideoPriceSortOrder.value = undefined;
  resetNormalMediaPagination();
  queryMediaData();
};

const handleShortVideoPriceSortClick = () => {
  shortVideoPriceSortOrder.value = shortVideoPriceSortOrder.value === "asc" ? "desc" : "asc";
  resetNormalMediaPagination();
  queryMediaData();
};

const handleXiaohongshuIndustrySelect = (industryType: number | string | undefined) => {
  if (xiaohongshuIndustryType.value === industryType) return;
  xiaohongshuIndustryType.value = industryType;
  resetNormalMediaPagination();
  queryMediaData();
};

const handleXiaohongshuFilterSelect = (key: string, optionId: NormalFilterValue) => {
  xiaohongshuFilterSelection.value[key] = optionId;
  if (key === "fans") {
    xiaohongshuCustomFansMin.value = undefined;
    xiaohongshuCustomFansMax.value = undefined;
    appliedXiaohongshuCustomFansMin.value = undefined;
    appliedXiaohongshuCustomFansMax.value = undefined;
  }
  if (key === "price") {
    xiaohongshuCustomPriceMin.value = undefined;
    xiaohongshuCustomPriceMax.value = undefined;
    appliedXiaohongshuCustomPriceMin.value = undefined;
    appliedXiaohongshuCustomPriceMax.value = undefined;
  }
  resetNormalMediaPagination();
  queryMediaData();
};

const handleXiaohongshuCustomFansChange = () => {
  const fansRange = getXiaohongshuCustomFansDraftRange();
  if (!fansRange.isValid) {
    showToastFail("最低粉丝数不能大于最高粉丝数");
    return;
  }

  xiaohongshuFilterSelection.value.fans = undefined;
  appliedXiaohongshuCustomFansMin.value = fansRange.priceMin;
  appliedXiaohongshuCustomFansMax.value = fansRange.priceMax;
  resetNormalMediaPagination();
  queryMediaData();
};

const handleXiaohongshuCustomPriceChange = () => {
  const priceRange = getXiaohongshuCustomPriceDraftRange();
  if (!priceRange.isValid) {
    showToastFail("最低价不能大于最高价");
    return;
  }

  xiaohongshuFilterSelection.value.price = undefined;
  appliedXiaohongshuCustomPriceMin.value = priceRange.priceMin;
  appliedXiaohongshuCustomPriceMax.value = priceRange.priceMax;
  resetNormalMediaPagination();
  queryMediaData();
};

const handleXiaohongshuPriceTypeSelect = (priceType: XiaohongshuPriceType) => {
  if (xiaohongshuPriceType.value === priceType) return;
  xiaohongshuPriceType.value = priceType;
  if (hasXiaohongshuFilterSelection("price") || hasXiaohongshuCustomPrice.value || xiaohongshuPriceSortOrder.value) {
    resetNormalMediaPagination();
    queryMediaData();
  }
};

const getXiaohongshuPriceSortTitle = computed(() => {
  if (!xiaohongshuPriceSortOrder.value) return "按价格升序排序";
  return xiaohongshuPriceSortOrder.value === "asc"
    ? "当前按价格升序排序，再次点击切换为降序"
    : "当前按价格降序排序，再次点击切换为升序";
});

const handleXiaohongshuPriceSortReset = () => {
  if (!xiaohongshuPriceSortOrder.value) return;
  xiaohongshuPriceSortOrder.value = undefined;
  resetNormalMediaPagination();
  queryMediaData();
};

const handleXiaohongshuPriceSortClick = () => {
  xiaohongshuPriceSortOrder.value = xiaohongshuPriceSortOrder.value === "asc" ? "desc" : "asc";
  resetNormalMediaPagination();
  queryMediaData();
};

const handleMediaSearch = () => {
  const keyword = mediaSearchInput.value.trim();
  const remarks = remarksSearchInput.value.trim();
  if (isLocalMedia.value) {
    if (keyword.length > 100) {
      showToastFail("媒体名称不能超过 100 个字符");
      return;
    }
    if (remarks.length > 100) {
      showToastFail("备注不能超过 100 个字符");
      return;
    }
  } else if (isXiaohongshu.value || isShortVideo.value) {
    if (keyword.length > 255) {
      showToastFail("账号名称不能超过 255 个字符");
      return;
    }
    if (remarks.length > 100) {
      showToastFail("备注不能超过 100 个字符");
      return;
    }
  } else if (keyword && !/^\d+$/.test(keyword)) {
    showToastFail("媒体 ID 请输入数字");
    return;
  }
  resetNormalMediaPagination();
  queryMediaData();
};

const handleMediaReset = () => {
  mediaSearchInput.value = "";
  remarksSearchInput.value = "";
  favoriteGroupFilter.value = undefined;
  selectedMediaType.value = "news";
  favoriteProviderMediaIds.value = [];
  favoritePendingProviderMediaIds.value = [];
  loadFavoriteProviderMediaIds();
  normalFilterSelection.value = {};
  normalSortSelection.value = {};
  customPriceMin.value = undefined;
  customPriceMax.value = undefined;
  appliedCustomPriceMin.value = undefined;
  appliedCustomPriceMax.value = undefined;
  selfMediaFilterSelection.value = {};
  selfCustomPriceMin.value = undefined;
  selfCustomPriceMax.value = undefined;
  appliedSelfCustomPriceMin.value = undefined;
  appliedSelfCustomPriceMax.value = undefined;
  selfPriceSortOrder.value = undefined;
  wechatMediaFilterSelection.value = {};
  wechatPriceField.value = "price0";
  wechatPriceSortOrder.value = undefined;
  weiboMediaFilterSelection.value = {};
  weiboPriceField.value = "price0";
  weiboPriceSortOrder.value = undefined;
  shortVideoFilterSelection.value = {};
  shortVideoCustomFansMin.value = undefined;
  shortVideoCustomFansMax.value = undefined;
  appliedShortVideoCustomFansMin.value = undefined;
  appliedShortVideoCustomFansMax.value = undefined;
  shortVideoCustomPriceMin.value = undefined;
  shortVideoCustomPriceMax.value = undefined;
  appliedShortVideoCustomPriceMin.value = undefined;
  appliedShortVideoCustomPriceMax.value = undefined;
  shortVideoPriceSortOrder.value = undefined;
  xiaohongshuIndustryType.value = undefined;
  xiaohongshuFilterSelection.value = {};
  xiaohongshuCustomFansMin.value = undefined;
  xiaohongshuCustomFansMax.value = undefined;
  appliedXiaohongshuCustomFansMin.value = undefined;
  appliedXiaohongshuCustomFansMax.value = undefined;
  xiaohongshuCustomPriceMin.value = undefined;
  xiaohongshuCustomPriceMax.value = undefined;
  appliedXiaohongshuCustomPriceMin.value = undefined;
  appliedXiaohongshuCustomPriceMax.value = undefined;
  xiaohongshuPriceType.value = 1;
  xiaohongshuPriceSortOrder.value = undefined;
  selectedPropertyId.value = undefined;
  normalMediaPage.value = 1;
  normalMediaList.value = [];
  normalMediaHasMore.value = false;
  normalMediaLoadError.value = false;
  loadTypeFilterData();
  queryMediaData();
};

const handleMediaRefresh = () => {
  resetNormalMediaPagination();
  queryMediaData();
};

function resetNormalMediaPagination() {
  normalMediaPage.value = 1;
  normalMediaList.value = [];
  normalMediaHasMore.value = false;
  normalMediaLoadError.value = false;
}

async function refreshFavoriteFilteredNormalMedia() {
  if ((!isLocalMedia.value && !isXiaohongshu.value && !isShortVideo.value) || favoriteGroupFilter.value === undefined) return;
  resetNormalMediaPagination();
  await queryMediaData();
}

async function loadTypeFilterData() {
  const type = selectedMediaType.value;
  filterLoading.value = true;
  const jobs: Promise<unknown>[] = [];
  if (!facetsByCategory.value[type]) {
    jobs.push(queryCatalogFacets(categoryIds[type]).then(({ data }) => {
      facetsByCategory.value[type] = data.result || {};
    }));
  }
  if (type === "xiaohongshu" && !xiaohongshuCategoryLoaded.value) {
    jobs.push(queryCemaMarketingXiaohongshuCategoryList().then(({ data }) => {
      xiaohongshuCategories.value = normalizeXiaohongshuCategories(extractRows(data));
      xiaohongshuCategoryLoaded.value = xiaohongshuCategories.value.length > 0;
    }));
  }
  if (!propertyOptions.value.length) {
    jobs.push(queryCemaMarketingPropertyList().then(({ data }) => {
      propertyOptions.value = extractRows(data);
    }));
  }
  jobs.push((async () => {
    if (!normalCategories.value.length) {
      const { data } = await queryCemaMarketingCategoryList({ level: 0 });
      normalCategories.value = extractRows(data);
    }
    await Promise.allSettled(normalCategoryRoots.value.map(async (root: any) => {
      const rootId = getOptionId(root);
      if (rootId === undefined || normalCategoryChildren.value[String(rootId)]) return;
      if (Array.isArray(root.children)) {
        normalCategoryChildren.value[String(rootId)] = root.children;
        return;
      }
      const { data } = await queryCemaMarketingCategoryList({ level: rootId });
      normalCategoryChildren.value[String(rootId)] = extractRows(data);
    }));
  })());
  const [localResult] = await Promise.allSettled(jobs);
  if (selectedMediaType.value !== type) return;
  filterLoading.value = false;
  if (!facetsByCategory.value[type] && localResult?.status === "rejected" && !normalCategories.value.length) {
    showToastFail("部分媒体筛选项暂不可用");
  }
}

async function queryMediaData(append = false) {
  const mediaType = currentMediaType.value;
  const isLocalMediaType = ["news", "self", "wechat", "weibo"].includes(mediaType.key);
  const isPagedMediaType = isLocalMediaType || mediaType.key === "xiaohongshu" || mediaType.key === "shortVideo";
  if (append && !isPagedMediaType) return;
  if (mediaType.key === "news") {
    const customPriceRange = getCustomPriceRange();
    if (customPriceRange.hasValue && !customPriceRange.isValid) {
      showToastFail("最低价不能大于最高价");
      return;
    }
  } else if (mediaType.key === "self") {
    const customPriceRange = getSelfCustomPriceRange();
    if (customPriceRange.hasValue && !customPriceRange.isValid) {
      showToastFail("最低价不能大于最高价");
      return;
    }
  }

  const shouldProtectRequest = isPagedMediaType;
  const requestId = shouldProtectRequest ? ++normalMediaRequestId : 0;
  const normalPage = normalMediaPage.value;
  if (append) {
    normalMediaLoadingMore.value = true;
  } else {
    mediaLoading.value = true;
  }
  if (isPagedMediaType) normalMediaLoadError.value = false;

  try {
    const params: any = mediaType.key === "news"
      ? buildNormalMediaQueryParams()
      : mediaType.key === "self"
        ? buildSelfMediaQueryParams()
        : mediaType.key === "wechat"
          ? buildWechatMediaQueryParams()
          : mediaType.key === "weibo"
            ? buildWeiboMediaQueryParams()
            : mediaType.key === "xiaohongshu"
              ? buildXiaohongshuQueryParams()
              : mediaType.key === "shortVideo"
                ? buildShortVideoQueryParams()
                : { page: 1 };

    let request;
    if (mediaType.listType === "shortVideo") {
      request = queryCemaMarketingShortVideoList(params);
    } else if (mediaType.listType === "xiaohongshu") {
      request = queryCemaMarketingXiaohongshuList(params);
    } else {
      request = queryCemaMarketingMediaList(params);
    }

    const { data: response } = await request;
    if (shouldProtectRequest && (requestId !== normalMediaRequestId || selectedMediaType.value !== mediaType.key)) return;

    if (isPagedMediaType) {
      const isShortVideoMedia = mediaType.key === "shortVideo";
      const rows = isShortVideoMedia ? extractShortVideoMediaRows(response) : extractNormalMediaRows(response);
      const total = isShortVideoMedia ? extractShortVideoMediaTotal(response) : extractNormalMediaTotal(response);
      normalMediaList.value = append ? [...normalMediaList.value, ...rows] : rows;
      mediaTotal.value = total ?? normalMediaList.value.length;
      normalMediaHasMore.value = total === undefined
        ? rows.length >= 20
        : normalMediaList.value.length < total;
    } else {
      const rows = extractRows(response);
      mediaTotal.value = extractTotal(response, rows);
    }
  } catch (error: any) {
    if (shouldProtectRequest && (requestId !== normalMediaRequestId || selectedMediaType.value !== mediaType.key)) return;

    if (isPagedMediaType && append) {
      normalMediaPage.value = Math.max(normalPage - 1, 1);
      normalMediaLoadError.value = true;
      showToastFail(error.err_msg || "加载更多媒体失败");
    } else {
      if (isPagedMediaType) {
        normalMediaList.value = [];
        normalMediaHasMore.value = false;
      }
      mediaTotal.value = 0;
      showToastFail(error.err_msg || "获取提供方媒体失败");
    }
  } finally {
    if (!shouldProtectRequest || (requestId === normalMediaRequestId && selectedMediaType.value === mediaType.key)) {
      mediaLoading.value = false;
      normalMediaLoadingMore.value = false;
    }
  }
}

function handlePageScroll(event: Event) {
  const target = event.target as HTMLElement;
  savedScrollTop.value = target.scrollTop;
  if (target.scrollHeight - target.scrollTop - target.clientHeight < 240) {
    loadNextNormalMediaPage();
  }
}

function savePageScrollPosition() {
  savedScrollTop.value = scrollRef.value?.scrollTop || 0;
}

function restorePageScrollPosition() {
  if (!savedScrollTop.value) return;
  nextTick(() => {
    requestAnimationFrame(() => {
      if (scrollRef.value) scrollRef.value.scrollTop = savedScrollTop.value;
    });
  });
}

function loadNextNormalMediaPage() {
  if (
    (!isLocalMedia.value && !isXiaohongshu.value && !isShortVideo.value) ||
    mediaLoading.value ||
    normalMediaLoadingMore.value ||
    !normalMediaHasMore.value
  ) return;

  normalMediaPage.value += 1;
  queryMediaData(true);
}

function handleToggleFavorite(row: any) {
  const providerMediaId = getProviderMediaId(row);
  if (providerMediaId === undefined) {
    showToastFail("媒体ID缺失，无法收藏");
    return;
  }

  if (isFavorited(row)) {
    doUnfavorite(row, providerMediaId);
    return;
  }

  favoriteMediaRow.value = row;
  favoriteFormGroup.value = undefined;
  favoriteDialogShow.value = true;
  loadFavoriteGroups();
}

async function submitFavorite() {
  const row = favoriteMediaRow.value;
  const providerMediaId = getProviderMediaId(row);
  if (!row || providerMediaId === undefined) {
    showToastFail("媒体ID缺失，无法收藏");
    return;
  }

  const groupValue = favoriteFormGroup.value;
  if (groupValue === undefined || groupValue === null || groupValue === "") {
    showToastFail("请选择或输入收藏分组");
    return;
  }

  favoriteLoading.value = true;
  setFavoritePending(providerMediaId, true);
  try {
    let groupId: number | string | undefined;
    const existingGroup = favoriteGroups.value.find((group) => String(group.id) === String(groupValue));
    if (existingGroup) {
      groupId = existingGroup.id;
    } else {
      const groupName = String(groupValue).trim();
      if (!groupName) {
        showToastFail("请输入收藏分组名称");
        return;
      }
      if (groupName.length > 50) {
        showToastFail("收藏分组名称不能超过 50 个字符");
        return;
      }

      showLoading("新建分组中...");
      const { data: response } = await createCemaMarketingFavoriteGroup({ name: groupName });
      const createdGroup = unwrapResult(response);
      groupId = createdGroup?.id;
      if (groupId === undefined || groupId === null) {
        await loadFavoriteGroups(false);
        groupId = favoriteGroups.value.find((group) => group.name === groupName)?.id;
      }
      if (groupId === undefined || groupId === null) {
        showToastFail("新建收藏分组失败");
        return;
      }
      favoriteFormGroup.value = groupId;
    }

    showLoading("收藏中...");
    await createCemaMarketingFavorite({
      group_id: groupId,
      media_type: getFavoriteMediaType(),
      provider_media_id: providerMediaId,
    });
    favoriteProviderMediaIds.value = [...favoriteProviderMediaIds.value, providerMediaId]
      .filter((id, index, ids) => ids.findIndex((item) => String(item) === String(id)) === index);
    favoriteDialogShow.value = false;
    showToastOk("收藏成功");
    await Promise.all([loadFavoriteProviderMediaIds(false), loadFavoriteGroups(false)]);
    await refreshFavoriteFilteredNormalMedia();
  } catch (error: any) {
    showToastFail(error?.err_msg || "收藏失败");
  } finally {
    favoriteLoading.value = false;
    setFavoritePending(providerMediaId, false);
  }
}

async function doUnfavorite(row: any, providerMediaId = getProviderMediaId(row)) {
  if (providerMediaId === undefined) return;

  setFavoritePending(providerMediaId, true);
  showLoading("取消收藏中...");
  try {
    await deleteCemaMarketingFavoriteByMedia(getFavoriteMediaType(), providerMediaId);
    favoriteProviderMediaIds.value = favoriteProviderMediaIds.value
      .filter((id) => String(id) !== String(providerMediaId));
    showToastOk("已取消收藏");
    await Promise.all([loadFavoriteProviderMediaIds(false), loadFavoriteGroups(false)]);
    await refreshFavoriteFilteredNormalMedia();
  } catch (error: any) {
    showToastFail(error?.err_msg || "取消收藏失败");
  } finally {
    setFavoritePending(providerMediaId, false);
  }
}

function handleOpenSubmissionDialog(row: any) {
  if (!["news", "self", "wechat", "weibo", "xiaohongshu", "shortVideo"].includes(selectedMediaType.value)) {
    showToastFail(`${currentMediaType.value.label}投稿功能暂未开放`);
    return;
  }

  submissionMediaRow.value = row;
  submissionDialogShow.value = true;
}

onActivated(restorePageScrollPosition);

onDeactivated(savePageScrollPosition);

onMounted(() => {
  loadTypeFilterData();
  queryMediaData();
  loadFavoriteProviderMediaIds();
  loadFavoriteGroups(false);
});
</script>

<style lang="scss" scoped>
.provider-media-list {
  gap: 10px;
  box-sizing: border-box;
  overflow-y: auto;
  overflow-x: hidden;
  -ms-overflow-style: none;
  scrollbar-width: none;

  &::-webkit-scrollbar {
    display: none;
  }

  .media-filter-panel {
    position: relative;
    flex-shrink: 0;
    overflow: hidden;
    border: 0;
    border-top: 1.5px solid #fff;
    border-left: 1.5px solid #fff;
    border-radius: var(--el-border-radius-base);
    background: linear-gradient(135deg, #fffaf3 0%, #fffdf9 28%, #fff 58%);

    &::after {
      position: absolute;
      top: 0;
      left: 0;
      width: 240px;
      height: 100%;
      background-image: radial-gradient(rgb(230 162 82 / 20%) 1px, transparent 1.5px);
      background-position: 9px 9px;
      background-size: 15px 15px;
      content: "";
      pointer-events: none;
      opacity: 0.55;
      mask-image: linear-gradient(135deg, rgb(0 0 0 / 85%), transparent 62%);
      -webkit-mask-image: linear-gradient(135deg, rgb(0 0 0 / 85%), transparent 62%);
    }

    .media-type-tabs {
      position: relative;
      z-index: 1;
      display: flex;
      align-items: stretch;
      min-height: 46px;
      padding: 0 14px;
      border-bottom: 1px solid rgb(230 162 82 / 10%);
      background-color: rgb(255 255 255 / 35%);

      .media-type-tabs-label {
        display: flex;
        align-items: center;
        width: 88px;
        flex-shrink: 0;
        padding: 0 12px;
        color: var(--el-text-color-secondary);
        font-size: 12px;
        font-weight: 500;
      }

      .media-type-tab-list {
        display: flex;
        align-items: stretch;
        min-width: 0;
        flex: 1;
        gap: 4px;
        overflow-x: auto;
      }

      .media-type-tab {
        position: relative;
        display: inline-flex;
        align-items: center;
        min-width: 72px;
        padding: 0 12px;
        border: 0;
        background: transparent;
        color: var(--el-text-color-regular);
        cursor: pointer;
        font-size: 12px;
        white-space: nowrap;
        transition: color 0.18s ease, background-color 0.18s ease;

        &:hover {
          background-color: rgb(255 157 61 / 7%);
          color: #d97706;
        }

        &.is-active {
          background-color: rgb(255 157 61 / 7%);
          color: #d97706;
          font-weight: 600;

          &::after {
            position: absolute;
            right: 12px;
            bottom: 0;
            left: 12px;
            height: 3px;
            border-radius: 3px 3px 0 0;
            background: linear-gradient(90deg, #ffb84d, #d97706);
            content: "";
          }
        }
      }

      .media-type-dot {
        width: 6px;
        height: 6px;
        margin-right: 5px;
        border-radius: 50%;
        background: #ff9d3d;

        &.is-self {
          background: #67c23a;
        }

        &.is-wechat {
          background: #36cfc9;
        }

        &.is-weibo {
          background: #f56c6c;
        }

        &.is-xiaohongshu {
          background: #ff2442;
        }

        &.is-shortVideo {
          background: #8b5cf6;
        }
      }
    }

    .media-filter-header {
      position: relative;
      z-index: 1;
      display: flex;
      align-items: center;
      justify-content: flex-start;
      gap: 12px;
      min-height: 48px;
      padding: 8px 14px;

      .media-filter-heading {
        display: flex;
        align-items: center;
        gap: 8px;

        .media-filter-icon {
          display: inline-flex;
          align-items: center;
          justify-content: center;
          width: 28px;
          height: 28px;
          flex-shrink: 0;
          border-radius: 8px;
          background: linear-gradient(135deg, #ffb84d, #ff9d3d);
          box-shadow: 0 2px 6px rgb(255 157 61 / 22%);
          color: #fff;
          font-size: 15px;
        }

        .media-filter-title {
          margin: 0;
          color: #f0820a;
          font-size: 15px;
          font-weight: 600;
          line-height: 20px;
          white-space: nowrap;
        }
      }

      .media-search {
        display: flex;
        min-width: 0;
        align-items: center;
        gap: 6px;

        .media-search-label {
          flex-shrink: 0;
          color: var(--el-text-color-secondary);
          font-size: 12px;
          white-space: nowrap;
        }

        :deep(.el-input) {
          width: 260px;
        }

        :deep(.el-input__wrapper) {
          background-color: rgb(255 255 255 / 50%);
          box-shadow: 0 0 0 1px rgb(245 158 11 / 18%) inset;
        }

        :deep(.el-input__wrapper.is-focus) {
          box-shadow: 0 0 0 1px #ffb84d inset;
        }
      }

      .media-filter-spacer {
        flex: 1;
      }

      .media-filter-actions {
        display: flex;
        align-items: center;
        gap: 6px;

        .media-list-total {
          margin-right: 10px;
          color: var(--el-text-color-secondary);
          font-size: 12px;
          white-space: nowrap;

          strong {
            padding: 0 2px;
            color: #f0820a;
            font-size: 14px;
          }
        }
      }
    }

    .media-filter-status {
      margin: 6px 14px;
      color: var(--el-text-color-secondary);
      font-size: 12px;
    }

    .media-options {
      position: relative;
      z-index: 1;
      min-height: 40px;
      padding: 2px 0 8px;

      .media-option-row {
        display: flex;
        align-items: stretch;
        min-height: 40px;

        & + .media-option-row {
          border-top: 1px solid rgb(230 162 82 / 7%);
        }

        .media-option-label {
          display: flex;
          align-items: flex-start;
          justify-content: center;
          width: 88px;
          flex-shrink: 0;
          padding: 0 12px;
          margin-top: 10px;
          color: var(--el-text-color-secondary);
          font-size: 12px;
          font-weight: 500;
        }

        .media-price-field-select {
          width: 80px;
          flex-shrink: 0;
          margin: 6px 0 6px 6px;

          &.xiaohongshu-price-field-select {
            width: 90px;

            :deep(.el-select__wrapper) {
              position: relative;
              justify-content: center;
              padding: 0 24px 0 8px;
            }

            :deep(.el-select__selection) {
              flex: 1;
              justify-content: center;
            }

            :deep(.el-select__selected-item) {
              text-align: center;
            }

            :deep(.el-select__caret) {
              position: absolute;
              right: 7px;
            }
          }

          :deep(.el-select__wrapper) {
            min-height: 28px;
            padding: 0 6px;
            border-radius: 14px;
            background: linear-gradient(135deg, #fff4e5, #fffaf3);
            box-shadow: 0 0 0 1px rgb(240 130 10 / 16%);
            transition: background-color 0.18s ease, box-shadow 0.18s ease;
          }

          :deep(.el-select__selected-item) {
            color: #d97706;
            font-size: 12px;
            font-weight: 600;
          }

          :deep(.el-select__caret) {
            color: #d97706;
          }

          &:hover {
            :deep(.el-select__wrapper) {
              background: #ffeed8;
              box-shadow: 0 0 0 1px rgb(240 130 10 / 30%);
            }
          }
        }

        .media-option-values {
          display: flex;
          align-items: center;
          flex-wrap: wrap;
          gap: 4px 5px;
          padding: 6px 10px;

          .media-option-chip {
            display: inline-flex;
            align-items: center;
            min-height: 24px;
            padding: 2px 10px;
            border: 0;
            border-radius: 13px;
            background: transparent;
            color: var(--el-text-color-regular);
            cursor: pointer;
            font-size: 12px;
            line-height: 16px;
            transition: color 0.18s ease, background-color 0.18s ease;

            .media-verification-option-icon {
              width: 14px;
              height: 14px;
              flex-shrink: 0;
              margin-right: 3px;
              color: var(--el-text-color-placeholder);

              &.is-yellowV {
                color: var(--el-color-warning);
              }

              &.is-blueV {
                color: var(--el-color-primary);
              }

              &.is-redV {
                color: var(--el-color-danger);
              }

              &.is-orangeV {
                color: #f97316;
              }
            }

            &:hover {
              background-color: rgb(255 157 61 / 10%);
              color: #d97706;
            }

            &.is-active {
              background-color: rgb(255 157 61 / 12%);
              color: #d97706;
              font-weight: 600;
            }
          }

          .media-option-sub-label {
            margin-left: 20px;
            color: var(--el-text-color-secondary);
            font-size: 12px;
            font-weight: 500;
            white-space: nowrap;
          }

          &.media-sort-options {
            gap: 4px 8px;

            .media-sort-option {
              display: inline-flex;
              min-height: 24px;
              align-items: center;
              gap: 3px;
              padding: 2px 8px 2px 10px;
              border: 0;
              border-radius: 13px;
              background: transparent;
              color: var(--el-text-color-regular);
              cursor: pointer;
              font-size: 12px;
              line-height: 16px;
              white-space: nowrap;
              transition: color 0.18s ease, background-color 0.18s ease;

              &:hover {
                background-color: rgb(255 157 61 / 10%);
                color: #d97706;
              }

              &.is-active {
                background-color: rgb(255 157 61 / 12%);
                color: #d97706;
                font-weight: 600;
              }

              .media-sort-triangles {
                display: inline-flex;
                flex-direction: column;
                justify-content: center;
                gap: 0;
                color: var(--el-text-color-placeholder);
                font-size: 10px;
                line-height: 7px;

                .el-icon {
                  height: 7px;

                  &.is-active {
                    color: #d97706;
                  }
                }
              }
            }
          }

          .media-custom-price {
            display: inline-flex;
            align-items: center;
            gap: 5px;
            margin-left: 4px;

            :deep(.el-input-number) {
              width: 82px;
            }

            :deep(.el-input__wrapper) {
              padding: 0 8px;
              background-color: rgb(255 255 255 / 55%);
              box-shadow: 0 0 0 1px rgb(245 158 11 / 18%) inset;
            }

            :deep(.el-input__wrapper.is-focus) {
              box-shadow: 0 0 0 1px #ffb84d inset;
            }

            .media-custom-price-separator,
            .media-custom-price-unit {
              color: var(--el-text-color-secondary);
              font-size: 12px;
            }

            .media-custom-price-confirm {
              min-height: 24px;
              padding: 2px 9px;
              border: 0;
              border-radius: 13px;
              background-color: transparent;
              color: var(--el-text-color-regular);
              cursor: pointer;
              font-size: 12px;
              line-height: 16px;
              transition: color 0.18s ease, background-color 0.18s ease;

              &:hover:not(:disabled) {
                background-color: rgb(255 157 61 / 10%);
                color: #d97706;
              }

              &:disabled {
                color: var(--el-text-color-placeholder);
                cursor: not-allowed;
              }

              &.is-active {
                background-color: rgb(255 157 61 / 12%);
                color: #d97706;
                font-weight: 600;
              }
            }
          }
        }
      }

    }
  }
}

.favorite-media-info {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  border-radius: 8px;
  background: var(--el-fill-color-lighter);

  .favorite-media-logo {
    display: flex;
    width: 42px;
    height: 42px;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    overflow: hidden;
    border-radius: 12px;
    background: linear-gradient(135deg, #ffc774, #fe962e);
    color: #000000e3;
    font-size: 16px;
    font-weight: 700;

    img {
      width: 100%;
      height: 100%;
      object-fit: cover;
    }
  }

  .favorite-media-meta {
    display: flex;
    min-width: 0;
    flex-direction: column;
    gap: 4px;

    .favorite-media-name {
      overflow: hidden;
      color: var(--el-text-color-primary);
      font-size: 14px;
      line-height: 20px;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    .favorite-media-price {
      color: var(--el-text-color-secondary);
      font-size: 12px;

      em {
        margin: 0 2px;
        color: #f0820a;
        font-style: normal;
        font-weight: 600;
      }
    }
  }
}

.favorite-form {
  margin-top: 14px;

  :deep(.el-form-item) {
    margin-bottom: 0;
  }

  .favorite-form-tip {
    margin-top: 5px;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    line-height: 18px;
  }
}

@media (max-width: 820px) {
  .provider-media-list {
    .media-filter-panel {
      .media-filter-header {
        flex-wrap: wrap;

        .media-filter-spacer {
          display: none;
        }

        .media-search {
          order: 3;
          width: 100%;
          max-width: none;

          :deep(.el-input) {
            width: 100%;
          }
        }

        .media-filter-actions {
          width: 100%;
        }
      }
    }
  }
}
</style>
