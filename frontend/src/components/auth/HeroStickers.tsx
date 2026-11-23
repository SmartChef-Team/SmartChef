/**
 * Декоративные стикеры герой-секции (помидор, лимон, морковь, лист) —
 * перенесены из дизайн-макета «SmartChef — макет сайта».
 */

export function HeroStickers() {
  return (
    <>
      {/* Помидор */}
      <svg
        className="stk"
        style={{ left: '5%', top: 150, width: 104, height: 104, transform: 'rotate(-14deg)' }}
        viewBox="0 0 100 100"
        aria-hidden="true"
      >
        <circle cx="50" cy="57" r="38" fill="#FF5A36" />
        <path
          d="M50 20c4 6 10 8 16 8-4 4-6 8-5 14-4-3-7-3-11 0-4-3-7-3-11 0 1-6-1-10-5-14 6 0 12-2 16-8z"
          fill="#0C4A2C"
        />
        <ellipse cx="34" cy="52" rx="7" ry="4" fill="#fff" opacity=".4" transform="rotate(-35 34 52)" />
      </svg>

      {/* Лимон */}
      <svg
        className="stk"
        style={{ right: '6%', top: 120, width: 118, height: 118, transform: 'rotate(12deg)' }}
        viewBox="0 0 100 100"
        aria-hidden="true"
      >
        <circle cx="50" cy="50" r="42" fill="#FFD84A" />
        <circle cx="50" cy="50" r="34" fill="#FFF3B0" />
        <path d="M50 16v68M16 50h68M26 26l48 48M74 26L26 74" stroke="#FFD84A" strokeWidth="3" />
        <circle cx="50" cy="50" r="6" fill="#FFD84A" />
      </svg>

      {/* Морковь */}
      <svg
        className="stk"
        style={{ left: '11%', top: 300, width: 100, height: 100, transform: 'rotate(-8deg)' }}
        viewBox="0 0 100 100"
        aria-hidden="true"
      >
        <path d="M14 88L56 42Q64 34 72 42Q80 50 72 58Z" fill="#FF8A2B" />
        <path
          d="M66 40L82 22M72 46L92 38M62 34L68 14"
          stroke="#0C4A2C"
          strokeWidth="6"
          strokeLinecap="round"
          fill="none"
        />
        <path d="M38 64l9 4M28 76l8 3" stroke="#D96A0D" strokeWidth="3" strokeLinecap="round" />
      </svg>

      {/* Лист */}
      <svg
        className="stk"
        style={{ right: '13%', top: 290, width: 96, height: 96, transform: 'rotate(18deg)' }}
        viewBox="0 0 100 100"
        aria-hidden="true"
      >
        <path d="M50 92C18 72 12 40 50 8c38 32 32 64 0 84z" fill="#8FE0A9" />
        <path
          d="M50 90V28M50 52L36 40M50 64l14-12M50 76L38 64"
          stroke="#14804A"
          strokeWidth="3"
          strokeLinecap="round"
          fill="none"
        />
      </svg>
    </>
  )
}
