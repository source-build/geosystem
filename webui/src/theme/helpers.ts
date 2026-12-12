interface RgbaResult {
  red: number;
  green: number;
  blue: number;
  rgba: string;
}

function isHexColor(hex: string): boolean {
  const cleanHex = hex.trim().replace(/^#/, "");
  return /^[0-9A-F]{3}$|^[0-9A-F]{6}$/i.test(cleanHex);
}

function isRgbValue(r: number, g: number, b: number): boolean {
  const isValid = (value: number) =>
    Number.isInteger(value) && value >= 0 && value <= 255;
  return isValid(r) && isValid(g) && isValid(b);
}

export function hexToRgba(hex: string, opacity: number): RgbaResult {
  if (!isHexColor(hex)) {
    throw new Error("Invalid hex color format");
  }

  let cleanHex = hex.trim().replace(/^#/, "").toUpperCase();

  if (cleanHex.length === 3) {
    cleanHex = cleanHex
      .split("")
      .map((char) => char.repeat(2))
      .join("");
  }

  const [red, green, blue] = cleanHex
    .match(/\w\w/g)!
    .map((x) => parseInt(x, 16));

  const validOpacity = Math.max(0, Math.min(1, opacity));

  const rgba = `rgba(${red}, ${green}, ${blue}, ${validOpacity.toFixed(2)})`;

  return { red, green, blue, rgba };
}

export function hexToRgb(hexColor: string): number[] {
  if (!isHexColor(hexColor)) {
    throw new Error("Invalid hex color format");
  }

  const cleanHex = hexColor.replace(/^#/, "");
  let hex = cleanHex;

  if (hex.length === 3) {
    hex = hex
      .split("")
      .map((char) => char.repeat(2))
      .join("");
  }

  const hexPairs = hex.match(/../g);
  if (!hexPairs) {
    throw new Error("Invalid hex color format");
  }

  return hexPairs.map((hexPair) => parseInt(hexPair, 16));
}

export function rgbToHex(r: number, g: number, b: number): string {
  if (!isRgbValue(r, g, b)) {
    throw new Error("Invalid RGB color values");
  }

  const toHex = (value: number) => {
    const hex = value.toString(16);
    return hex.length === 1 ? `0${hex}` : hex;
  };

  return `#${toHex(r)}${toHex(g)}${toHex(b)}`;
}

export function getLightColor(
  color: string,
  level: number,
  isDark: boolean = false,
): string {
  if (!isHexColor(color)) {
    throw new Error("Invalid hex color format");
  }

  if (isDark) {
    return getDarkColor(color, level);
  }

  const rgb = hexToRgb(color);
  const lightRgb = rgb.map((value) =>
    Math.floor((255 - value) * level + value),
  );

  return rgbToHex(lightRgb[0], lightRgb[1], lightRgb[2]);
}

export function getDarkColor(color: string, level: number): string {
  if (!isHexColor(color)) {
    throw new Error("Invalid hex color format");
  }

  const rgb = hexToRgb(color);
  const darkRgb = rgb.map((value) => Math.floor(value * (1 - level)));

  return rgbToHex(darkRgb[0], darkRgb[1], darkRgb[2]);
}
