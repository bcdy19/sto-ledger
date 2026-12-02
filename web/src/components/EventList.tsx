import { Link } from 'react-router-dom';
import type { LedgerEvent } from '../api';
import { ago, amount, eventName, eventTone, sameAddress, shortAddress } from '../format';

function Party({ address, label }: { address: string | null; label?: string }) {
  if (!address) return null;
  return (
    <Link to={`/wallets/${address}`} className="party">
      {label ?? <span className="mono">{shortAddress(address)}</span>}
    </Link>
  );
}

function reasonText(event: LedgerEvent) {
  if (event.detail.reason != null) return `사유 ${event.detail.reason}`;
  if (event.detail.institution) return event.detail.institution;
  return null;
}

// Recent activity. `focus` is the wallet being viewed, whose own name is left out of each line.
export function EventList({ events, focus }: { events: LedgerEvent[]; focus?: string }) {
  if (events.length === 0) return <p className="empty">아직 반영된 업무가 없습니다.</p>;
  return (
    <ol className="events">
      {events.map((e) => {
        const other = sameAddress(e.wallet, focus) ? e.counterparty : e.wallet;
        const otherLabel = sameAddress(e.wallet, focus) ? e.counterpartyLabel : e.walletLabel;
        const extra = reasonText(e);
        return (
          <li key={`${e.txHash}-${e.logIndex}`}>
            <span className={`tag tag-${eventTone(e.event)}`}>{eventName(e)}</span>
            <span className="event-body">
              {focus ? (
                <Party address={other} label={otherLabel} />
              ) : (
                <>
                  <Party address={e.wallet} label={e.walletLabel} />
                  {e.counterparty && (
                    <>
                      <span className="arrow" aria-label="에서">
                        →
                      </span>
                      <Party address={e.counterparty} label={e.counterpartyLabel} />
                    </>
                  )}
                </>
              )}
              {extra && <span className="muted">{extra}</span>}
            </span>
            <span className="event-amount">{e.amount != null && `${amount(e.amount)}주`}</span>
            <span className="event-meta">
              {e.instructionLabel && <span className="mono">{e.instructionLabel}</span>}
              <span title={e.blockTime}>
                #{e.blockNumber} · {ago(e.blockTime)}
              </span>
            </span>
          </li>
        );
      })}
    </ol>
  );
}
