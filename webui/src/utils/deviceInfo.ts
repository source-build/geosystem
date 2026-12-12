export function getOperatingSystem() {
  const userAgent = navigator.userAgent.toLowerCase();
  if (userAgent.includes("mac os x")) {
    return "macOS";
  } else if (userAgent.includes("windows")) {
    return "Windows";
  } else if (userAgent.includes("linux")) {
    return "Linux";
  } else if (userAgent.includes("android")) {
    return "Android";
  } else if (userAgent.includes("ios")) {
    return "iOS";
  } else {
    return "Unknown Device";
  }
}

export function getBrowserInfo() {
  const userAgent = navigator.userAgent.toLowerCase();
  let browserName = "Unknown";
  let browserVersion = "Unknown";

  if (userAgent.includes("edge")) {
    browserName = "Microsoft Edge";
    const versionMatch = userAgent.match(/edge\/([\d.]+)/);
    if (versionMatch && versionMatch[1]) {
      browserVersion = versionMatch[1];
    }
  } else if (userAgent.includes("edg")) {
    browserName = "Microsoft Edge (Chromium)";
    const versionMatch = userAgent.match(/edg\/([\d.]+)/);
    if (versionMatch && versionMatch[1]) {
      browserVersion = versionMatch[1];
    }
  } else if (userAgent.includes("chrome")) {
    if (!userAgent.includes("opr") && !userAgent.includes("brave")) {
      browserName = "Google Chrome";
      const versionMatch = userAgent.match(/chrome\/([\d.]+)/);
      if (versionMatch && versionMatch[1]) {
        browserVersion = versionMatch[1];
      }
    }
  } else if (userAgent.includes("firefox")) {
    browserName = "Mozilla Firefox";
    const versionMatch = userAgent.match(/firefox\/([\d.]+)/);
    if (versionMatch && versionMatch[1]) {
      browserVersion = versionMatch[1];
    }
  } else if (userAgent.includes("safari")) {
    if (!userAgent.includes("chrome") && !userAgent.includes("edge")) {
      browserName = "Safari";
      const versionMatch = userAgent.match(/version\/([\d.]+)/);
      if (versionMatch && versionMatch[1]) {
        browserVersion = versionMatch[1];
      }
    }
  } else if (userAgent.includes("opr")) {
    browserName = "Opera";
    const versionMatch = userAgent.match(/opr\/([\d.]+)/);
    if (versionMatch && versionMatch[1]) {
      browserVersion = versionMatch[1];
    }
  } else if (userAgent.includes("brave")) {
    browserName = "Brave";
    const versionMatch = userAgent.match(/brave\/([\d.]+)/);
    if (versionMatch && versionMatch[1]) {
      browserVersion = versionMatch[1];
    }
  }

  return {
    name: browserName,
    version: browserVersion,
    userAgent: navigator.userAgent,
  };
}

export interface BrowserFingerprintInfo {
  fingerprint: string;
  rawData: {
    baseInfo: string[];
    advancedInfo: string[];
  };
  generationTime: Date;
}

export async function generateBrowserFingerprint(): Promise<BrowserFingerprintInfo> {
  const baseInfo: string[] = [
    navigator.userAgent,
    navigator.platform,
    navigator.hardwareConcurrency.toString(),
    navigator.deviceMemory?.toString() || "unknown",
    navigator.language,
    new Date().getTimezoneOffset().toString(),
    `${screen.width}x${screen.height}:${screen.colorDepth}`,
    navigator.cookieEnabled ? "cookies=on" : "cookies=off",
    navigator.doNotTrack ? "dnt=on" : "dnt=off",
  ];

  const advancedInfo: string[] = [];

  try {
    const mimeTypes = Array.from(navigator.mimeTypes).map((mt) => mt.type);
    advancedInfo.push(`mime=${mimeTypes.sort().join(",")}`);
  } catch (e) {
    advancedInfo.push("mime=unknown");
  }

  try {
    const fontTest = await testAvailableFonts();
    advancedInfo.push(`fonts=${fontTest}`);
  } catch (e) {
    advancedInfo.push("fonts=unknown");
  }

  try {
    const canvasFingerprint = getCanvasFingerprint();
    advancedInfo.push(`canvas=${canvasFingerprint}`);
  } catch (e) {
    advancedInfo.push("canvas=unknown");
  }

  const rawFingerprint = [...baseInfo, ...advancedInfo].join("|");

  const fingerprint = hashString(rawFingerprint);

  return {
    fingerprint,
    rawData: {
      baseInfo,
      advancedInfo,
    },
    generationTime: new Date(),
  };
}

function testAvailableFonts(): Promise<string> {
  return new Promise((resolve) => {
    const testFonts: string[] = [
      "Arial",
      "Times New Roman",
      "Courier New",
      "Microsoft YaHei",
      "SimSun",
      "Helvetica",
      "Roboto",
      "PingFang SC",
      "Arial Unicode MS",
    ];
    const defaultFont = "sans-serif";

    const canvas = document.createElement("canvas");
    const ctx = canvas.getContext("2d");

    if (!ctx) {
      resolve("canvas-unsupported");
      return;
    }

    canvas.width = 200;
    canvas.height = 50;
    ctx.font = `16px ${defaultFont}`;

    const defaultWidth = ctx.measureText("abcdefghijklmnopqrstuvwxyz").width;
    const availableFonts: string[] = [];

    testFonts.forEach((font) => {
      try {
        ctx.font = `16px "${font}", ${defaultFont}`;
        const testWidth = ctx.measureText("abcdefghijklmnopqrstuvwxyz").width;
        if (Math.abs(testWidth - defaultWidth) > 0.1) {
          availableFonts.push(font);
        }
      } catch (e) {}
    });

    resolve(availableFonts.join(","));
  });
}

function getCanvasFingerprint(): string {
  const canvas = document.createElement("canvas");
  const ctx = canvas.getContext("2d");

  if (!ctx) {
    return "canvas-unsupported";
  }

  canvas.width = 256;
  canvas.height = 64;

  ctx.fillStyle = "#f00";
  ctx.fillRect(0, 0, 256, 64);
  ctx.fillStyle = "#0f0";
  ctx.font = "16px Arial";
  ctx.fillText("browser-fingerprint", 10, 30);

  const gradient = ctx.createLinearGradient(0, 0, 256, 0);
  gradient.addColorStop(0, "#00f");
  gradient.addColorStop(1, "#f00");
  ctx.fillStyle = gradient;
  ctx.fillRect(0, 40, 256, 20);

  return canvas.toDataURL("image/png").slice(0, 100);
}

function hashString(str: string): string {
  let hash = 0;
  for (let i = 0; i < str.length; i++) {
    const char = str.charCodeAt(i);
    hash = (hash << 5) - hash + char;
    hash = hash & hash;
  }
  return Math.abs(hash).toString(16).padStart(8, "0");
}
