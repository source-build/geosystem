import COS from "cos-js-sdk-v5";
import OSS from "ali-oss";
import { storeConfig } from "@/hooks/config";
import { joinUrl } from "./url";

export class OSD {
  cos: COS | null = null;
  oss: OSS | null = null;
  options: any = null;

  constructor({ cos, oss, options }: { cos?: COS; oss?: OSS; options: any }) {
    if (!cos && !oss) {
      throw new Error("对象存储实例均未初始化");
    }
    if (cos) {
      this.cos = cos;
    }
    if (oss) {
      this.oss = oss;
    }
    this.options = options;
  }

  checkInit(): boolean {
    return this.cos || this.oss;
  }

  deleteObject(key: string): Promise<any> {
    return new Promise((resolve, reject) => {
      if (!this.checkInit()) return reject("对象存储实例均未初始化");

      if (this.cos) {
        this.cos.deleteObject(
          {
            Bucket: this.options.Bucket,
            Region: this.options.Region,
            Key: key,
          },
          function (err, data) {
            if (err) {
              reject(err);
            } else {
              resolve(data);
            }
          },
        );
        return;
      }

      if (this.oss) {
      }
    });
  }

  deleteMultipleObject(keys: string[]): Promise<any> {
    return new Promise((resolve, reject) => {
      if (!this.checkInit()) return reject("对象存储实例均未初始化");

      if (this.cos) {
        this.cos.deleteMultipleObject(
          {
            Bucket: this.options.bucket,
            Region: this.options.region,
            Objects: keys.map((key) => ({ Key: key })),
          },
          function (err, data) {
            if (err) {
              reject(err);
            } else {
              resolve(data);
            }
          },
        );
        return;
      }

      if (this.oss) {
      }
    });
  }
}

export function osdUrl(path: string) {
  if (!storeConfig.osdDomain) return path;
  return joinUrl(storeConfig.osdDomain, path);
}
