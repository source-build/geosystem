export const deriveCityCode = (countyCode: string): string => {
  if (!countyCode || countyCode.length !== 6) {
    console.warn("无效的区县编码格式");
    return countyCode;
  }

  return countyCode.substring(0, 4) + "00";
};

export const deriveProvinceCode = (countyCode: string): string => {
  if (!countyCode || countyCode.length !== 6) {
    console.warn("无效的区县编码格式");
    return countyCode;
  }

  return countyCode.substring(0, 2) + "0000";
};

export const deriveAdminCodes = (countyCode: string) => {
  if (!countyCode || countyCode.length !== 6) {
    console.warn("无效的区县编码格式");
    return {
      original: countyCode,
      county: countyCode,
      city: "",
      province: "",
    };
  }

  return {
    original: countyCode,
    county: countyCode,
    city: deriveCityCode(countyCode),
    province: deriveProvinceCode(countyCode),
  };
};
