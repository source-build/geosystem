import {
  getLoginCaptchaEnabled,
  initLoginCaptcha,
  verifyLoginCaptcha,
} from "@/api/login";

export type LoginCaptchaPurpose = "admin_login" | "tenant_login";

export type CaptchaTracePoint = [number, number, number];

export function useLoginCaptcha(purpose: LoginCaptchaPurpose) {
  const enabled = ref<boolean | null>(null);
  const loading = ref(false);
  const challengeId = ref("");
  const backgroundImage = ref("");
  const captchaToken = ref("");

  const loadEnabled = async () => {
    loading.value = true;
    try {
      const { data: response } = await getLoginCaptchaEnabled();
      enabled.value = response?.result?.enabled === true;
      return enabled.value;
    } catch {
      enabled.value = null;
      return false;
    } finally {
      loading.value = false;
    }
  };

  const init = async () => {
    challengeId.value = "";
    backgroundImage.value = "";
    captchaToken.value = "";

    try {
      const { data: response } = await initLoginCaptcha({
        purpose,
        canvas_width: 300,
      });
      const result = response?.result;
      if (!result?.challenge_id) {
        return response?.err_msg || "验证码加载失败";
      }

      challengeId.value = result.challenge_id;
      backgroundImage.value = result.background_image || "";
      return true;
    } catch (error: any) {
      return error?.err_msg || "验证码加载失败";
    }
  };

  const verify = async (offsetX: number, trace: CaptchaTracePoint[]) => {
    if (!challengeId.value) {
      return "验证码已失效，请重新获取";
    }

    try {
      const { data: response } = await verifyLoginCaptcha({
        purpose,
        challenge_id: challengeId.value,
        offset_x: Math.round(offsetX),
        trace,
      });
      const token = response?.result?.captcha_token;
      if (!token) {
        return response?.err_msg || "验证码验证失败";
      }

      captchaToken.value = token;
      return true;
    } catch (error: any) {
      captchaToken.value = "";
      return error?.err_msg || "验证码验证失败";
    }
  };

  const reset = () => {
    challengeId.value = "";
    backgroundImage.value = "";
    captchaToken.value = "";
  };

  return {
    enabled,
    loading,
    challengeId,
    backgroundImage,
    captchaToken,
    loadEnabled,
    init,
    verify,
    reset,
  };
}
