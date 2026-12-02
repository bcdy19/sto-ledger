import { Link, useNavigate } from 'react-router-dom';
import { useEvents, useHoldings, useOverview } from '../api';
import { BreakdownBar, BreakdownLegend } from '../components/Breakdown';
import { EventList } from '../components/EventList';
import { amount, ratio, shortAddress } from '../format';

export function HoldingsPage() {
  const overview = useOverview();
  const holdings = useHoldings();
  const events = useEvents(12);
  const navigate = useNavigate();
  const summary = overview.data?.summary;

  return (
    <>
      <section className="stats" aria-label="요약">
        <Stat label="총발행" value={summary ? `${amount(summary.totalSupply)}주` : '–'} />
        <Stat label="보유자 / 등록 투자자" value={summary ? `${summary.holders} / ${summary.investors}` : '–'} />
        <Stat label="처리된 지시" value={summary ? `${summary.instructions}건` : '–'} />
        <Stat label="반영된 이벤트" value={summary ? `${summary.events}건` : '–'} />
      </section>

      <section className="panel">
        <div className="panel-head">
          <h2>계좌관리기관별 보유</h2>
          <p className="help">기관 합계는 소속 지갑 잔고의 합입니다.</p>
        </div>
        <div className="institutions">
          {summary?.institutions.map((it) => {
            const share = ratio(it.balance, summary.totalSupply);
            return (
              <div key={it.institution} className="institution">
                <div className="institution-row">
                  <strong>{it.institution}</strong>
                  <span>{amount(it.balance)}주</span>
                </div>
                <div className="bar bar-small" aria-hidden="true">
                  <span className="seg seg-institution" style={{ width: `${share}%` }} />
                </div>
                <p className="help">
                  지갑 {it.wallets}개 · 비중 {share.toFixed(1)}%
                </p>
              </div>
            );
          })}
        </div>
      </section>

      <div className="split">
        <section className="panel">
          <div className="panel-head">
            <h2>투자자별 보유 현황</h2>
            <BreakdownLegend />
          </div>
          {holdings.isError && <p className="message error">보유 현황을 불러오지 못했습니다.</p>}
          <div className="table-wrap">
            <table className="holdings">
              <thead>
                <tr>
                  <th scope="col">투자자</th>
                  <th scope="col">기관</th>
                  <th scope="col" className="num">총잔고</th>
                  <th scope="col" className="num">처분가능</th>
                  <th scope="col" className="num">질권</th>
                  <th scope="col" className="num">압류</th>
                  <th scope="col" className="num">처분제한</th>
                  <th scope="col">구성</th>
                </tr>
              </thead>
              <tbody>
                {holdings.data?.map((h) => (
                  <tr key={h.wallet} onClick={() => navigate(`/wallets/${h.wallet}`)}>
                    <th scope="row">
                      <Link to={`/wallets/${h.wallet}`} className="investor" onClick={(e) => e.stopPropagation()}>
                        {h.label ?? shortAddress(h.wallet)}
                      </Link>
                      {h.label && <span className="mono sub">{shortAddress(h.wallet)}</span>}
                      {!h.verified && <span className="tag tag-debit">거래 정지</span>}
                    </th>
                    <td>{h.institution || '–'}</td>
                    <td className="num strong">{amount(h.balance)}</td>
                    <td className="num">{amount(h.available)}</td>
                    <Encumbrance value={h.pledged} />
                    <Encumbrance value={h.seized} />
                    <Encumbrance value={h.restricted} />
                    <td className="bar-cell">
                      <BreakdownBar holding={h} />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {holdings.data?.length === 0 && <p className="empty">등록된 투자자가 없습니다. make demo로 데이터를 만들 수 있습니다.</p>}
        </section>

        <section className="panel">
          <div className="panel-head">
            <h2>최근 업무</h2>
          </div>
          {events.data && <EventList events={events.data} />}
        </section>
      </div>
    </>
  );
}

function Stat({ label, value }: { label: string; value: string }) {
  return (
    <div className="stat">
      <span>{label}</span>
      <strong>{value}</strong>
    </div>
  );
}

function Encumbrance({ value }: { value: string }) {
  const zero = BigInt(value) === 0n;
  return <td className={`num ${zero ? 'zero' : 'locked'}`}>{amount(value)}</td>;
}
