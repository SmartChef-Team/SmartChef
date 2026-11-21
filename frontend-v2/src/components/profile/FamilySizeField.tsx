/**
 * Степпер «Размер семьи» как в макете: − число + и подпись
 * с правильным склонением (1 человек / 2 человека / 5 человек).
 */

interface FamilySizeFieldProps {
  value: number
  onIncrement: () => void
  onDecrement: () => void
  min?: number
  max?: number
  disabled?: boolean
}

function plural(n: number): string {
  const mod10 = n % 10
  const mod100 = n % 100
  if (mod10 === 1 && mod100 !== 11) return 'человек'
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return 'человека'
  return 'человек'
}

export function FamilySizeField({
  value,
  onIncrement,
  onDecrement,
  min = 1,
  max = 12,
  disabled = false,
}: FamilySizeFieldProps) {
  return (
    <>
      <label>Размер семьи</label>
      <div style={{ display: 'flex', alignItems: 'center', gap: 16, marginBottom: 20 }}>
        <button
          type="button"
          className="bt b2"
          style={{ width: 48, padding: 0, fontSize: 22 }}
          aria-label="Меньше"
          disabled={disabled || value <= min}
          onClick={onDecrement}
        >
          −
        </button>
        <b style={{ font: '700 28px Unbounded, Onest, sans-serif', minWidth: 40, textAlign: 'center' }}>{value}</b>
        <button
          type="button"
          className="bt b2"
          style={{ width: 48, padding: 0, fontSize: 22 }}
          aria-label="Больше"
          disabled={disabled || value >= max}
          onClick={onIncrement}
        >
          +
        </button>
        <span className="hn" style={{ margin: 0 }}>
          {plural(value)}
        </span>
      </div>
    </>
  )
}
