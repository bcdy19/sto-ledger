import { Link, useParams } from 'react-router-dom';
import { ApiError, useOverview, useWallet } from '../api';
import { BreakdownBar, BreakdownLegend } from '../components/Breakdown';
import { amount, dateTime, eventName, eventTone, sameAddress, shortAddress, shortHash } from '../format';

export function WalletPage() {
  const { address = '' } = useParams();
  const wallet = useWallet(address);
  const explorer = useOverview().data?.token.explorer;

  if (wallet.isError) {
    const notFound = wallet.error instanceof ApiError && wallet.error.status === 404;
    return (
      <>
        <BackLink />
        <p className="message error">{notFound ? '원장에 없는 지갑입니다.' : '지갑 정보를 불러오지 못했습니다.'}</p>
      </>
    );
  }
  if (!wallet.data) return <BackLink />;

  const { holding, pledges, restrictions, events } = wallet.data;
  return (
    <>
      <BackLink />
      <section className="panel wallet-head">
        <div>
          <h2>{holding.label ?? '투자자 지갑'}</h2>
          <p className="mono address">{holding.wallet}</p>
        </div>
        <div className="wallet-tags">
          <span className="pill">{holding.institution || '미등록'}</span>
          <span className={`tag ${holding.verified ? 'tag-credit' : 'tag-debit'}`}>{holding.verified ? '거래 가능' : '거래 정지'}</span>
        </div>
      </section>

      <section className="panel">
        <div className="panel-head">
          <h2>잔량 구성</h2>
          <p className="help">총잔고 {amount(holding.balance)}주 = 처분가능 + 질권 + 압류 + 처분제한</p>
        </div>
        <BreakdownBar holding={holding} size="large" />
        <BreakdownLegend holding={holding} />
      </section>

      <div className="split even">
        <section className="panel">
          <div className="panel-head">
            <h2>질권</h2>
          </div>
          {pledges.length === 0 ? (
            <p className="empty">설정된 질권이 없습니다.</p>
          ) : (
            <table className="plain">
              <thead>
                <tr>
                  <th scope="col">질권자</th>
                  <th scope="col" className="num">수량</th>
                </tr>
              </thead>
              <tbody>
                {pledges.map((p) => (
                  <tr key={p.pledgee}>
                    <td>
                      {p.pledgeeLabel ?? <span className="mono">{shortAddress(p.pledgee)}</span>}
                      {p.pledgeeLabel && <span className="mono sub">{shortAddress(p.pledgee)}</span>}
                    </td>
                    <td className="num">{amount(p.amount)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </section>
        <section className="panel">
          <div className="panel-head">
            <h2>처분제한</h2>
          </div>
          {restrictions.length === 0 ? (
            <p className="empty">걸린 처분제한이 없습니다.</p>
          ) : (
            <table className="plain">
              <thead>
                <tr>
                  <th scope="col">사유 코드</th>
                  <th scope="col" className="num">수량</th>
                </tr>
              </thead>
              <tbody>
                {restrictions.map((r) => (
                  <tr key={r.reason}>
                    <td className="mono">{r.reason}</td>
                    <td className="num">{amount(r.amount)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </section>
      </div>

      <section className="panel">
        <div className="panel-head">
          <h2>업무 이력</h2>
          <p className="help">체인 이벤트에서 만든 기록입니다. 최근 100건.</p>
        </div>
        <div className="table-wrap">
          <table className="plain history">
            <thead>
              <tr>
                <th scope="col">시각</th>
                <th scope="col">업무</th>
                <th scope="col">지시번호</th>
                <th scope="col">상대</th>
                <th scope="col" className="num">수량</th>
                <th scope="col">블록 / 트랜잭션</th>
              </tr>
            </thead>
            <tbody>
              {events.map((e) => {
                const incoming = sameAddress(e.counterparty, holding.wallet);
                const other = incoming ? e.wallet : e.counterparty;
                const otherLabel = incoming ? e.walletLabel : e.counterpartyLabel;
                return (
                  <tr key={`${e.txHash}-${e.logIndex}`}>
                    <td>{dateTime(e.blockTime)}</td>
                    <td>
                      <span className={`tag tag-${eventTone(e.event)}`}>{eventName(e)}</span>
                      {e.detail.reason != null && <span className="muted"> 사유 {e.detail.reason}</span>}
                    </td>
                    <td className="mono">{e.instructionLabel ?? '–'}</td>
                    <td>
                      {other ? (
                        <Link to={`/wallets/${other}`} className="party">
                          {incoming ? '← ' : '→ '}
                          {otherLabel ?? <span className="mono">{shortAddress(other)}</span>}
                        </Link>
                      ) : (
                        '–'
                      )}
                    </td>
                    <td className="num">{e.amount != null ? amount(e.amount) : '–'}</td>
                    <td className="mono">
                      #{e.blockNumber} ·{' '}
                      {explorer ? (
                        <a href={`${explorer}/tx/${e.txHash}`} target="_blank" rel="noreferrer" className="party">
                          {shortHash(e.txHash)}
                        </a>
                      ) : (
                        <span title={e.txHash}>{shortHash(e.txHash)}</span>
                      )}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      </section>
    </>
  );
}

function BackLink() {
  return (
    <Link to="/" className="back-link">
      ← 보유 현황
    </Link>
  );
}
