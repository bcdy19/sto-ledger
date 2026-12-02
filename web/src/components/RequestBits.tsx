import type { OpsRequest } from '../api';
import { amount, kindName, shortAddress, statusNames } from '../format';

const steps = ['requested', 'signed', 'sent', 'executed'] as const;

// Four steps; a refused request stops red at the step where it ended.
export function StatusSteps({ request }: { request: OpsRequest }) {
  const failedAt = request.status === 'rejected' ? 1 : request.status === 'failed' ? 3 : -1;
  const reached = failedAt >= 0 ? failedAt : steps.indexOf(request.status as (typeof steps)[number]);
  return (
    <ol className="steps" aria-label={`상태: ${statusNames[request.status]}`}>
      {steps.map((step, i) => {
        let state = i < reached ? 'done' : i === reached ? 'current' : 'todo';
        if (i === failedAt) state = 'bad';
        if (request.status === 'executed' && i === 3) state = 'done';
        return (
          <li key={step} className={`step step-${state}`}>
            <span className="step-dot" aria-hidden="true" />
            <span className="step-label">{i === failedAt ? statusNames[request.status] : statusNames[step]}</span>
          </li>
        );
      })}
    </ol>
  );
}

function who(address: string | undefined, label: string | undefined) {
  if (!address) return '';
  return label ?? shortAddress(address);
}

// One line saying what the request does, e.g. "alice → carol 50주".
export function requestSummary(r: OpsRequest): string {
  const p = r.params;
  const wallet = who(p.wallet, r.walletLabel);
  const other = who(p.counterparty, r.counterpartyLabel);
  const units = p.amount ? `${amount(p.amount)}주` : '';
  switch (r.kind) {
    case 'bookTransfer':
      return `${wallet} → ${other} ${units} (${p.institution} 에이전트)`;
    case 'pledge':
    case 'releasePledge':
      return `${wallet} ${units}, 질권자 ${other}`;
    case 'restrict':
    case 'releaseRestriction':
      return `${wallet} ${units}, 사유 ${p.reason}`;
    case 'registerInvestor':
      return `${wallet} → ${p.institution}`;
    case 'setVerified':
      return wallet;
    default:
      return `${wallet} ${units}`;
  }
}

export function KindLabel({ request }: { request: OpsRequest }) {
  return <>{kindName(request.kind, request.params.verified)}</>;
}
