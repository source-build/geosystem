<template>
  <div class="full-layout" style="overflow-y: auto">
    <div class="card m-15">
      <div class="container-head">
        <div class="container-head-column">
          <h5 class="container-label">微信公众号自定义菜单</h5>
        </div>
        <el-button type="primary" @click="submitForm" v-if="!isEmptyConfig"
          >保存</el-button
        >
        <el-button type="success" @click="releaseSubmitForm">发布</el-button>
      </div>
      <span class="form-item-desc mb-20" style="margin-top: 0"
        >发布后才会更新到微信公众号。</span
      >

      <div class="container" v-loading="loading">
        <div class="device-container">
          <div class="nav">
            <div class="item-icon flex justify-center items-center">
              <f-svg-icon name="keyboard-collapse" size="18" color="#010101" />
            </div>
            <div
              class="item"
              :class="{ 'item-active': curMenusIndex == index }"
              v-for="(item, index) in menus"
              @click="curMenusIndex = index"
            >
              <span class="label" :style="!item.name && 'color: #979797'">{{
                item.name || "未配置"
              }}</span>
              <div
                class="children"
                v-if="item.children.length > 0 && item.isUseChild"
              >
                <div class="child" v-for="child in item.children">
                  {{ child.name }}
                </div>
              </div>
            </div>
          </div>
        </div>
        <div class="form-container">
          <el-form
            style="max-width: 450px"
            label-position="right"
            label-width="auto"
            ref="ruleFormRef"
            class="form"
          >
            <div class="flex" style="flex-direction: column; row-gap: 10px">
              <div class="item">
                <el-form-item label="菜单名称" prop="name">
                  <div class="content-item">
                    <el-input
                      v-model="curMenu.name"
                      placeholder="请输入菜单名称 0-6个文字"
                      maxlength="6"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc">一级菜单名称</span>
                </el-form-item>
              </div>
              <div class="item">
                <el-form-item label="菜单配置">
                  <div class="content-item">
                    <el-radio-group v-model="curMenu.isUseChild">
                      <el-radio :value="true">配置子菜单</el-radio>
                      <el-radio :value="false">不配置子菜单</el-radio>
                    </el-radio-group>
                  </div>
                </el-form-item>
              </div>
              <template v-if="curMenu.isUseChild">
                <div class="item">
                  <el-form-item label="子菜单">
                    <div class="content-item">
                      <div class="child-menus">
                        <div
                          class="child-item"
                          v-for="(item, indx) in curMenu.children"
                        >
                          <span class="label">{{ item.name }}</span>
                          <div class="active">
                            <el-button
                              link
                              type="primary"
                              icon="Edit"
                              @click="openEditChildMenuFormDialog(item)"
                            />
                            <el-button
                              link
                              type="danger"
                              icon="Delete"
                              @click="deleteChildMenu(indx)"
                            />
                          </div>
                        </div>
                        <el-button
                          class="my-15 mx-20"
                          link
                          type="primary"
                          @click="openChildMenuFormDialog"
                          :disabled="curMenu.children.length >= 5"
                          >添加子菜单({{ curMenu.children.length }}/5)
                        </el-button>
                      </div>
                    </div>
                  </el-form-item>
                </div>
              </template>
              <template v-else>
                <div class="item">
                  <el-form-item label="菜单类型">
                    <div class="content-item">
                      <el-radio-group v-model="curMenu.type">
                        <el-radio :value="1">跳转网页</el-radio>
                        <el-radio :value="2" disabled>跳转小程序</el-radio>
                        <el-radio :value="3" disabled>点击类型</el-radio>
                      </el-radio-group>
                    </div>
                  </el-form-item>
                </div>
                <div class="item">
                  <el-form-item label="网页链接" prop="url">
                    <div class="content-item">
                      <el-input
                        v-model="curMenu.url"
                        placeholder="请输入网页链接"
                        maxlength="255"
                        show-word-limit
                      />
                    </div>
                  </el-form-item>
                </div>
              </template>
            </div>
          </el-form>
        </div>
      </div>
    </div>

    <el-dialog
      v-model="childMenuDialogShow"
      :title="`${childMenuFormData.form.number > 0 ? '新增' : '编辑'}子菜单`"
      destroy-on-close
      append-to-body
      width="450px"
    >
      <el-form
        ref="childMenuRuleFormRef"
        :model="childMenuFormData.form"
        :rules="childMenuFormData.rules"
        label-position="right"
        label-width="auto"
      >
        <el-row :gutter="20">
          <el-col :span="24">
            <el-form-item label="菜单名称" prop="name">
              <el-input
                v-model="childMenuFormData.form.name"
                placeholder="请输入菜单名称"
                maxlength="6"
                show-word-limit
              />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="菜单类型">
              <div class="content-item">
                <el-radio-group v-model="childMenuFormData.form.type">
                  <el-radio :value="1">跳转网页</el-radio>
                  <el-radio :value="2" disabled>跳转小程序</el-radio>
                  <el-radio :value="3" disabled>点击类型</el-radio>
                </el-radio-group>
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="24" v-if="childMenuFormData.form.type == 1">
            <el-form-item label="网页链接" prop="url">
              <el-input
                v-model="childMenuFormData.form.url"
                placeholder="请输入网页链接"
                maxlength="255"
                show-word-limit
              />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="childMenuDialogShow = false">取 消</el-button>
          <el-button type="primary" @click="confirmChildMenuFormDialog"
            >确认</el-button
          >
        </div>
      </template>
    </el-dialog>
  </div>
</template>
<script setup lang="ts">
import {
  queryWechatWebMenu,
  releaseWechatWebMenu,
  saveWechatWebMenu,
} from "@/api/applicationManage/wechatWeb";
import { showToastFail, showLoading, showToastOk } from "@/components/f-toast";
import { FormInstance, FormRules } from "element-plus";

const loading = ref(false);
const isEmptyConfig = ref(false);
const menus = ref<any[]>([
  {
    number: 1,
    name: "",
    type: 1,
    isUseChild: true,
    children: [],
  },
  {
    number: 2,
    name: "",
    type: 1,
    isUseChild: false,
    children: [],
  },
  {
    number: 3,
    name: "",
    type: 1,
    isUseChild: false,
    children: [],
  },
]);
const curMenusIndex = ref<any>(0);
const curMenu = computed(() => menus.value[curMenusIndex.value]);
const childMenuDialogShow = ref(false);
const childMenuRuleFormRef = ref<any>(null);
const childMenuFormData = reactive({
  form: <any>{
    name: "",
    url: "",
    type: 1,
    number: 0,
  },
  rules: <FormRules>{
    name: [{ required: true, message: "请输入完整", trigger: "blur" }],
    url: [{ required: true, message: "请输入完整", trigger: "blur" }],
  },
});

const openChildMenuFormDialog = () => {
  childMenuFormData.form.name = "";
  childMenuFormData.form.url = "";
  childMenuFormData.form.type = 1;
  childMenuFormData.form.number = 0;
  childMenuDialogShow.value = true;
};
const openEditChildMenuFormDialog = (item: any) => {
  childMenuFormData.form.name = item.name;
  childMenuFormData.form.url = item.url;
  childMenuFormData.form.type = item.type;
  childMenuFormData.form.number = item.number;
  childMenuDialogShow.value = true;
};
const confirmChildMenuFormDialog = async () => {
  const validate = await childMenuRuleFormRef.value.validate((valid: any) => {
    return valid;
  });
  if (!validate) {
    return;
  }

  if (childMenuFormData.form.number > 0) {
    const item = curMenu.value.children.find(
      (e: any) => e.number == childMenuFormData.form.number,
    );
    if (!item) {
      childMenuDialogShow.value = false;
      return;
    }

    console.log("编辑子菜单", item);

    item.name = childMenuFormData.form.name;
    item.url = childMenuFormData.form.url;
    item.type = childMenuFormData.form.type;

    childMenuDialogShow.value = false;
    return;
  }

  if (
    curMenu.value.children.find(
      (e: any) => e.name == childMenuFormData.form.name,
    )
  ) {
    showToastFail("已存在相同的菜单名称");
    childMenuDialogShow.value = false;
    return;
  }

  curMenu.value.children.push({
    name: childMenuFormData.form.name,
    url: childMenuFormData.form.url,
    type: childMenuFormData.form.type,
    number: curMenu.value.children.length + 1,
  });

  childMenuDialogShow.value = false;
};
const deleteChildMenu = (index: number) => {
  curMenu.value.children.splice(index, 1);
};
const submitForm = async () => {
  for (let i = 0; i < menus.value.length; i++) {
    const item = menus.value[i];
    if (!item.name) continue;
    if (!item.isUseChild && !item.url) {
      showToastFail(`菜单“${item.name}” 网页链接不能为空`);
      return;
    }
  }

  showLoading();
  try {
    await saveWechatWebMenu({ data: JSON.stringify(menus.value) });
    showToastOk("保存成功");
    queryWechatWebMenuRequest();
  } catch (error: any) {
    console.log(error);
    showToastFail(error.err_msg);
  }
};
const releaseSubmitForm = async () => {
  showLoading();
  try {
    await releaseWechatWebMenu();
    showToastOk("发布成功");
  } catch (error: any) {
    console.log(error);
    showToastFail(error.err_msg);
  }
};
const queryWechatWebMenuRequest = async () => {
  loading.value = true;
  try {
    const { data: response } = await queryWechatWebMenu();
    if (!response.result) return;

    console.log("配置", JSON.parse(response.result));
    menus.value = JSON.parse(response.result);
  } catch (error: any) {
    console.log(error);
    showToastFail(error.err_msg);
  } finally {
    loading.value = false;
  }
};

queryWechatWebMenuRequest();
</script>
<style lang="scss" scoped>
.container {
  margin-top: 30px;
  display: flex;

  .form {
    display: flex;
    flex-direction: column;

    .item {
      .content-item {
        width: 100%;
        display: flex;
        align-items: center;
      }

      .unit {
        font-size: 13px;
        margin: 0 10px;
      }
    }
  }
  .child-menus {
    display: flex;
    flex-direction: column;
    border: 1px solid #e7e7e7;
    border-radius: 8px;
    .child-item {
      display: flex;
      align-items: center;
      padding: 10px 20px;
      border: 1px solid transparent;
      margin: -1px;
      transition: all 0.3s;
      border-radius: 8px;

      &:hover {
        border: 1px solid var(--el-color-primary);
      }

      .label {
        width: 150px;
      }
      .active {
      }
    }
  }
  .device-container {
    width: 300px;
    height: 500px;
    border: 1px solid #dcdcdc;
    display: flex;
    align-items: flex-end;

    .nav {
      display: flex;
      width: 100%;
      height: 45px;
      border-top: 1px solid #dcdcdc;

      .item-icon {
        padding: 0 15px;
      }
      .item {
        position: relative;
        flex: 1;
        border: 1px solid #dcdcdc;
        margin: -1px -1px -1px 0px;
        display: flex;
        align-items: center;
        justify-content: center;
        cursor: pointer;

        .label {
          font-size: 14px;
          color: #010101;
        }

        .children {
          position: absolute;
          bottom: 50px;
          left: 0;
          right: 0;
          border: 1px solid #dcdcdc;

          .child {
            font-size: 14px;
            color: #010101;
            padding: 10px 0;
            display: flex;
            align-items: center;
            justify-content: center;
            border: 1px solid #dcdcdc;
            margin: -1px -1px -1px -1px;
          }
        }
      }
      .item-active {
        border: 1px solid var(--el-color-primary);
        position: relative;
        z-index: 1;
      }
    }
  }
  .form-container {
    flex: 1;
    margin-left: 20px;
  }
  .form-item-desc {
    display: flex;
    font-size: 12px;
    color: #a8a8a8;
    line-height: 1.5;
    margin-top: 5px;
  }
}
</style>
