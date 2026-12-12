import axios, {
  AxiosError,
  AxiosRequestConfig,
  GenericAbortSignal,
} from "axios";
import { getLocalStoreToken, setTokenToLocalStore } from "./auth";
import router from "@/router";
import { dayjs, ElMessageBox } from "element-plus";
import { ResponseErr } from "@/types/response";
import jsonBig from "json-bigint";

const jsonBigString = new jsonBig({ storeAsString: true });

const instance = axios.create({
  transformResponse: [
    function (data) {
      if (typeof data === "string") {
        try {
          return jsonBigString.parse(data);
        } catch (error) {
          return data;
        }
      } else {
        return data;
      }
    },
  ],
});
const baseURL = import.meta.env.VITE_APP_API_GATEWAY;
instance.defaults.headers.post["Content-Type"] =
  import.meta.env.VITE_APP_HTTP_CONTENT_TYPE;
instance.defaults.timeout = 1000 * 30;

instance.interceptors.request.use(useRequest, useRequestError);
instance.interceptors.response.use(useResponse, useResponseError);

function useRequest(config: any) {
  config.headers.Authorization = `Bearer ${getLocalStoreToken()}`;
  return config;
}

function useRequestError(error: any) {
  return Promise.reject(error);
}

function useResponse(response: any) {
  if (response.headers.renewal || response.headers.Renewal) {
    setTokenToLocalStore(response.headers.renewal || response.headers.Renewal);
  }

  if (response.status === 200) {
    return Promise.resolve(response);
  }

  return Promise.reject(response);
}

function useResponseError(error: AxiosError) {
  const { response, code } = error;
  if (!response) {
    if (code == AxiosError.ERR_CANCELED) {
      return Promise.reject(new ResponseErr(10700, "请求取消"));
    }

    return Promise.reject(new ResponseErr(10400, "网络连接失败"));
  }

  const renewal = response.headers.renewal || response.headers.Renewal;
  if (renewal) {
    setTokenToLocalStore(renewal);
  }

  const { status, data }: any = response;
  if (!data) {
    return Promise.reject(new ResponseErr(10400, "请求失败"));
  }
  if (status === 403) {
    if (data.code == 40333) {
      return Promise.reject({ code: -1, err_msg: data.msg });
    }

    return Promise.reject({ code: -1, err_msg: data.msg });
  }
  if (status === 404) {
    return Promise.reject({ code: -1, err_msg: "访问的资源不存在" });
  }
  if (status === 400) {
    return handleClientBusinessError(data);
  }
  if (status === 500) {
    if (data.err_msg && response.headers["x-trace-id"]) {
      data.err_msg += `，Request ID：${response.headers["x-trace-id"]}`;
    }
    return handleServerBusinessError(data);
  }

  return Promise.reject(data);
}

function handleClientBusinessError(data: any) {
  switch (data.code) {
    case 10440:
      data.err_msg = "登录过期";
      ElMessageBox.confirm(data.err_msg, "警告", {
        confirmButtonText: "重新登录",
        type: "warning",
        showCancelButton: false,
        closeOnClickModal: false,
        closeOnPressEscape: false,
      }).then(() => {
        router.push({ path: "/login", replace: true });
      });
      break;
    case 10600:
      let text = `你的账号已被临时封号！`;
      if (data.result) {
        text = `你的账号已被临时封号，解封时间：${data.result.release_time ? dayjs(data.result.release_time).format("YYYY-MM-DD HH:mm:ss") : "无"}，封号原因：${data.result.describe || "无"}！`;
      }
      ElMessageBox.confirm(text, "临时封号提醒", {
        confirmButtonText: "我知道了",
        type: "warning",
        showCancelButton: false,
        closeOnClickModal: false,
        closeOnPressEscape: false,
      }).then(() => {
        router.push({ path: "/login", replace: true });
      });
      break;
    case 10402:
      ElMessageBox.confirm("你的账号已被永久封号，无法登录!", "永久封号提醒", {
        confirmButtonText: "我知道了",
        type: "warning",
        showCancelButton: false,
        closeOnClickModal: false,
        closeOnPressEscape: false,
      }).then(() => {
        router.push({ path: "/login", replace: true });
      });
      break;
    case 10415:
      ElMessageBox.confirm(
        "检测到你的IP发生了改变，为了数据安全，请重新登录!",
        "IP发生变化",
        {
          confirmButtonText: "退出系统",
          type: "warning",
          showCancelButton: false,
          closeOnClickModal: false,
          closeOnPressEscape: false,
        },
      ).then(() => {
        router.push({ path: "/login", replace: true });
      });
      break;
    case 10442:
      ElMessageBox.confirm("你的账号已过期，请重新登录！", "账号过期", {
        confirmButtonText: "我知道了",
        type: "warning",
        showCancelButton: false,
        closeOnClickModal: false,
        closeOnPressEscape: false,
      });
      router.push({ path: "/login", replace: true });
      break;
    case 10406:
      if (data.err_msg == "此操作需要更高的权限") {
        ElMessageBox.confirm(
          "此操作需要更高的权限，你没有该权限！",
          "权限不足",
          {
            confirmButtonText: "我知道了",
            type: "warning",
            showCancelButton: false,
            closeOnClickModal: false,
            closeOnPressEscape: false,
          },
        );
        return Promise.reject(data);
      }
      router.push({ path: "/login", replace: true });
      break;
    case 10407:
      console.log("登录失效");
      router.push({ path: "/login" });
      break;
    case 10408:
      router.push({ path: "/login", replace: true });
      break;
    case 10409:
      let device_type = "";
      switch (data.result.device_type) {
        case "MOBILE":
          device_type = "手机";
          break;
        case "WEB":
          device_type = "电脑端";
          break;
        case "H5":
          device_type = "手机浏览器";
          break;
        case "WECHAT_WEB":
          device_type = "微信公众号";
          break;
      }

      console.log("账号在别处登录");
      ElMessageBox.confirm(
        `账号于${data.result.login_time}在${data.result.place}地区使用${
          device_type || "未知设备"
        }异地登录，登录IP：${data.result.ip}，登录设备：${
          data.result.device_name
        }。`,
        "账号在别处登录",
        {
          confirmButtonText: "退出系统",
          type: "warning",
          showCancelButton: false,
          closeOnClickModal: false,
          closeOnPressEscape: false,
        },
      ).then(() => {
        router.push({ path: "/login", replace: true });
      });
      break;
  }

  return Promise.reject(data);
}

function handleServerBusinessError(data: any) {
  return Promise.reject(data);
}

export default class Request {
  static GET(
    url: string,
    params = {},
    signal?: GenericAbortSignal,
    headers = {},
  ) {
    return this.request({
      url,
      method: "GET",
      params,
      signal,
      headers,
    });
  }

  static POST(
    url: string,
    params = {},
    signal?: GenericAbortSignal,
    headers = {},
  ) {
    return this.request({ url, method: "POST", params, signal, headers });
  }

  static DELETE(
    url: string,
    params = {},
    signal?: GenericAbortSignal,
    headers = {},
  ) {
    return this.request({ url, method: "DELETE", params, signal, headers });
  }

  static PUT(
    url: string,
    params = {},
    signal?: GenericAbortSignal,
    headers = {},
  ) {
    return this.request({ url, method: "PUT", params, signal, headers });
  }

  static PATCH(
    url: string,
    params = {},
    signal?: GenericAbortSignal,
    headers = {},
  ) {
    return this.request({ url, method: "PATCH", params, signal, headers });
  }

  static request(config: any) {
    let { url, method, params, headers, signal, responseType, timeout } =
      config;
    url = baseURL + url;
    const m = method.toUpperCase();
    let conf: AxiosRequestConfig = {
      url: url,
      method: m,
      signal: signal,
      headers: headers,
    };
    if (timeout !== undefined) conf.timeout = timeout;
    if (responseType) {
      conf.responseType = responseType;
    }
    if (m == "GET") {
      conf.params = params;
    } else {
      conf.data = params;
    }
    return instance(conf);
  }

  static DOWNLOAD(url: string) {
    return this.request({ url, method: "GET", responseType: "blob" });
  }

  static axios(config: any) {
    if (config.isBaseURL) {
      config.url = baseURL + config.url;
    }
    return axios(config);
  }

  static async download(config: {
    url: string;
    params?: any;
    fileName?: string;
    headers?: Record<string, string>;
    withToken?: boolean;
    signal?: GenericAbortSignal;
  }) {
    const {
      url,
      params = {},
      fileName,
      headers = {},
      withToken = true,
      signal,
    } = config;
    const fullUrl = baseURL + url;

    const requestHeaders: Record<string, string> = { ...headers };

    if (withToken) {
      const token = getLocalStoreToken();
      requestHeaders.Authorization = `Bearer ${token}`;
    }

    const axiosConfig: AxiosRequestConfig = {
      url: fullUrl,
      method: "GET",
      params,
      signal,
      responseType: "blob",
      headers: requestHeaders,
    };

    const response = await axios(axiosConfig);
    let downloadFileName = fileName;
    if (!downloadFileName) {
      const contentDisposition = response.headers["content-disposition"];
      if (contentDisposition) {
        const filenameRegex = /filename[^;=\n]*=((['"]).*?\2|[^;\n]*)/;
        const matches = filenameRegex.exec(contentDisposition);
        if (matches != null && matches[1]) {
          downloadFileName = decodeURIComponent(
            matches[1].replace(/['"]/g, ""),
          );
        }
      }
    }
    if (!downloadFileName) {
      downloadFileName = "download";
    }
    const blob = new Blob([response.data]);
    const downloadUrl = window.URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = downloadUrl;
    link.download = downloadFileName;
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
    window.URL.revokeObjectURL(downloadUrl);
    return response;
  }
}
