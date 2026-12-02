import type { Holding } from '../api';
import { amount, ratio } from '../format';

const parts = [
  { key: 'available', label: '처분가능' },
  { key: 'pledged', label: '질권' },
  { key: 'seized', label: '압류' },
  { key: 'restricted', label: '처분제한' },
] as const;

// One bar per holding: how much of the balance can move and what holds the rest.
export function BreakdownBar({ holding, size = 'small' }: { holding: Holding; size?: 'small' | 'large' }) {
  const total = holding.balance;
  const empty = BigInt(total) === 0n;
  const title = parts.map((p) => `${p.label} ${amount(holding[p.key])}`).join(' · ');
  return (
    <div className={`bar bar-${size}`} role="img" aria-label={title} title={title}>
      {empty ? (
        <span className="bar-empty" />
      ) : (
        parts.map((p) => {
          const width = ratio(holding[p.key], total);
          return width > 0 ? <span key={p.key} className={`seg seg-${p.key}`} style={{ width: `${width}%` }} /> : null;
        })
      )}
    </div>
  );
}

export function BreakdownLegend({ holding }: { holding?: Holding }) {
  return (
    <ul className="legend">
      {parts.map((p) => (
        <li key={p.key}>
          <span className={`swatch seg-${p.key}`} />
          {p.label}
          {holding && <strong>{amount(holding[p.key])}</strong>}
        </li>
      ))}
    </ul>
  );
}
