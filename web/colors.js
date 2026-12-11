// Cores dos atletas, como configuradas no evento do Arena (vermelho × azul no wrestling,
// branco × preto no beach wrestling, ou o que o organizador escolher).
const DEFAULTS = { home: '#c8102e', away: '#2f8fd8' };
const NAMED = { white: '#ffffff', black: '#000000', red: '#ff0000', blue: '#0000ff', green: '#008000', yellow: '#ffff00' };

// Aceita "#rgb", "#rrggbb" (com ou sem #) e alguns nomes; qualquer outra coisa é ignorada.
function toHex(value) {
  let v = String(value ?? '').trim().toLowerCase();
  v = (NAMED[v] ?? v).replace(/^#/, '');
  if (/^[0-9a-f]{3}$/.test(v)) v = v.replace(/./g, '$&$&');
  return /^[0-9a-f]{6}$/.test(v) ? `#${v}` : null;
}

const rgb = (hex) => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255);
function luminance(hex) {
  const [r, g, b] = rgb(hex).map((c) => (c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4));
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}
const isLight = (hex) => luminance(hex) > 0.55;
const isDark = (hex) => luminance(hex) < 0.012; // preto ou quase; o azul escuro do Arena não entra

function colorName(hex) {
  if (isDark(hex)) return 'Preto';
  const [r, g, b] = rgb(hex);
  const max = Math.max(r, g, b), d = max - Math.min(r, g, b);
  if (d / max < 0.15) return isLight(hex) ? 'Branco' : 'Cinza';
  const hue = (60 * (max === r ? (g - b) / d : max === g ? (b - r) / d + 2 : (r - g) / d + 4) + 360) % 360;
  if (hue < 20 || hue >= 330) return 'Vermelho';
  if (hue < 45) return 'Laranja';
  if (hue < 70) return 'Amarelo';
  if (hue < 170) return 'Verde';
  if (hue < 260) return 'Azul';
  return 'Roxo';
}

/** colors = snapshot.colors ({ athlete1, athlete1Text, athlete2, athlete2Text }). */
export function sideColors(colors) {
  const side = (key, n) => {
    const color = toHex(colors?.[`athlete${n}`]) ?? DEFAULTS[key];
    const text = toHex(colors?.[`athlete${n}Text`]);
    const light = isLight(color);
    // texto do Arena só vale se der para ler sobre a cor
    const readable = text && Math.abs(luminance(text) - luminance(color)) > 0.3;
    return { color, light, dark: isDark(color), text: readable ? text : light ? '#111111' : '#ffffff', name: colorName(color) };
  };
  return { home: side('home', 1), away: side('away', 2) };
}
