import { showToast, showLoading, showToastFail, showToastOk } from "./f-toast";

export default {
  install(app: any) {
    app.provide("toast", {
      show: showToast,
      success: showToastOk,
      fail: showToastFail,
      loading: showLoading,
    });
  },
};
