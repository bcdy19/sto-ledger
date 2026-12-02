// Command demo runs a short registry scenario against the local Besu network and prints
// how each holder's balance splits into available and encumbered units after every step.
//
//	make network && make deploy && make demo
package main

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"flag"
	"fmt"
	"math/big"
	"os"
	"time"

	"github.com/bcdy19/sto-ledger/internal/chain"
	"github.com/bcdy19/sto-ledger/internal/contracts"
	"github.com/bcdy19/sto-ledger/internal/deployment"
	"github.com/bcdy19/sto-ledger/internal/devkeys"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// Restriction reason used in the demo. Reason codes are free-form uint16 values agreed off-chain.
const reasonDemo uint16 = 100

var (
	instA = bytes32("INST-A")
	instB = bytes32("INST-B")
)

type account struct {
	name string
	key  *ecdsa.PrivateKey
	addr common.Address
}

func devAccount(name string) account {
	return account{name: name, key: devkeys.Key(name), addr: devkeys.Address(name)}
}

type investor struct {
	account
	institution [32]byte
}

type demo struct {
	ctx      context.Context
	client   *ethclient.Client
	chainID  *big.Int
	token    *contracts.SecurityToken
	registry *contracts.IdentityRegistry
	tokenABI *abi.ABI
	names    map[common.Address]string
	nonces   map[common.Address]uint64

	run string
	seq int

	operator, agentA, agentB account
	alice, bob, carol        investor
	bank                     account
}

func main() {
	rpcURL := flag.String("rpc", "http://127.0.0.1:8645", "JSON-RPC endpoint of a Besu node")
	deploymentFile := flag.String("deployment", "deployments/3643.json", "file written by Deploy.s.sol")
	flag.Parse()

	if err := run(*rpcURL, *deploymentFile); err != nil {
		fmt.Fprintln(os.Stderr, "\n오류:", err)
		os.Exit(1)
	}
}

func run(rpcURL, deploymentFile string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	dep, err := deployment.Load(deploymentFile)
	if err != nil {
		return fmt.Errorf("%w (먼저 make deploy를 실행하세요)", err)
	}
	client, err := ethclient.DialContext(ctx, rpcURL)
	if err != nil {
		return err
	}
	chainID, err := client.ChainID(ctx)
	if err != nil {
		return fmt.Errorf("노드에 연결할 수 없습니다 (make network를 실행했나요?): %w", err)
	}
	if chainID.Uint64() != dep.ChainID {
		return fmt.Errorf("노드 체인 %s와 배포 파일 체인 %d가 다릅니다", chainID, dep.ChainID)
	}
	token, err := contracts.NewSecurityToken(dep.SecurityToken, client)
	if err != nil {
		return err
	}
	registry, err := contracts.NewIdentityRegistry(dep.IdentityRegistry, client)
	if err != nil {
		return err
	}
	tokenABI, err := contracts.SecurityTokenMetaData.GetAbi()
	if err != nil {
		return err
	}

	d := &demo{
		ctx: ctx, client: client, chainID: chainID, token: token, registry: registry, tokenABI: tokenABI,
		names:    map[common.Address]string{},
		nonces:   map[common.Address]uint64{},
		run:      time.Now().Format("060102150405"),
		operator: devAccount("operator"),
		agentA:   devAccount("agent-inst-a"),
		agentB:   devAccount("agent-inst-b"),
		alice:    investor{devAccount("alice"), instA},
		bob:      investor{devAccount("bob"), instA},
		carol:    investor{devAccount("carol"), instB},
		bank:     devAccount("bank"),
	}
	if d.operator.addr != dep.Operator {
		return fmt.Errorf("배포 파일의 운영자 %s가 로컬 운영자 키와 다릅니다", dep.Operator)
	}
	for _, a := range []account{d.operator, d.agentA, d.agentB, d.alice.account, d.bob.account, d.carol.account, d.bank} {
		d.names[a.addr] = a.name
	}
	d.names[dep.SecurityToken] = "token"

	return d.scenario(dep)
}

func (d *demo) scenario(dep deployment.Deployment) error {
	call := &bind.CallOpts{Context: d.ctx}
	name, _ := d.token.Name(call)
	symbol, _ := d.token.Symbol(call)
	code, _ := d.token.SecurityCode(call)
	fmt.Printf("STO 원장 데모: %s (%s, %s)\n", name, symbol, code)
	fmt.Printf("체인 %d (Besu QBFT) · 토큰 %s · 지시번호 접두어 %s\n", dep.ChainID, dep.SecurityToken.Hex(), d.run)
	fmt.Println("QBFT는 블록에 포함되는 즉시 확정됩니다. 아래 ✓는 모두 확정된 결과입니다.")

	d.step("준비", "계좌관리기관 에이전트를 지정하고 투자자 지갑을 등록합니다")
	if err := d.setup(); err != nil {
		return err
	}

	d.step("1", "발행: alice 1,000주, bob 500주")
	if err := d.send(d.operator, "issue alice 1,000", func(o *bind.TransactOpts) (*types.Transaction, error) {
		return d.token.Issue(o, d.nextID(), d.alice.addr, big.NewInt(1000))
	}, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return d.token.Issue(o, d.nextID(), d.bob.addr, big.NewInt(500))
	}); err != nil {
		return err
	}
	d.balances()

	d.step("2", "질권 설정: alice 300주를 bank에 담보로 / 처분제한: bob 200주 (사유 100)")
	if err := d.send(d.operator, "pledge, restrict", func(o *bind.TransactOpts) (*types.Transaction, error) {
		return d.token.Pledge(o, d.nextID(), d.alice.addr, d.bank.addr, big.NewInt(300))
	}, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return d.token.Restrict(o, d.nextID(), d.bob.addr, reasonDemo, big.NewInt(200))
	}); err != nil {
		return err
	}
	d.balances()

	d.step("3", "계좌대체: INST-A 에이전트가 alice → carol(INST-B)로 500주 이동")
	transferID := d.nextID()
	if err := d.send(d.agentA, "bookTransfer", func(o *bind.TransactOpts) (*types.Transaction, error) {
		return d.token.BookTransfer(o, transferID, d.alice.addr, d.carol.addr, big.NewInt(500))
	}); err != nil {
		return err
	}
	d.balances()

	available, err := d.token.AvailableOf(call, d.alice.addr)
	if err != nil {
		return err
	}
	tooMuch := new(big.Int).Add(available, big.NewInt(1))
	d.step("4", fmt.Sprintf("거절 확인: 질권이 걸린 수량은 움직일 수 없음 (alice 처분가능 %s주에 %s주 이동 시도)", commas(available), commas(tooMuch)))
	if err := d.expectReject(d.agentA, "InsufficientAvailable", func(o *bind.TransactOpts) (*types.Transaction, error) {
		return d.token.BookTransfer(o, d.nextID(), d.alice.addr, d.carol.addr, tooMuch)
	}); err != nil {
		return err
	}

	d.step("5", "거절 확인: INST-B 에이전트는 INST-A 고객 지갑을 움직일 수 없음")
	if err := d.expectReject(d.agentB, "NotAgentFor", func(o *bind.TransactOpts) (*types.Transaction, error) {
		return d.token.BookTransfer(o, d.nextID(), d.alice.addr, d.carol.addr, big.NewInt(10))
	}); err != nil {
		return err
	}

	d.step("6", "거절 확인: 3단계 지시번호를 다시 보내도 두 번 처리되지 않음")
	if err := d.expectReject(d.agentA, "DuplicateInstruction", func(o *bind.TransactOpts) (*types.Transaction, error) {
		return d.token.BookTransfer(o, transferID, d.alice.addr, d.carol.addr, big.NewInt(500))
	}); err != nil {
		return err
	}

	d.step("7", "질권 해제: alice 300주 / 처분제한 해제와 말소를 한 트랜잭션으로: bob 200주")
	if err := d.send(d.operator, "releasePledge, releaseAndRedeem", func(o *bind.TransactOpts) (*types.Transaction, error) {
		return d.token.ReleasePledge(o, d.nextID(), d.alice.addr, d.bank.addr, big.NewInt(300))
	}, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return d.token.ReleaseAndRedeem(o, d.nextID(), d.bob.addr, reasonDemo, big.NewInt(200), big.NewInt(200))
	}); err != nil {
		return err
	}
	d.balances()

	d.step("8", "콘솔에서 볼 수 있게 남겨 두는 담보: bob 질권 100주, carol 압류 120주, alice 처분제한 50주 (사유 300)")
	if err := d.send(d.operator, "pledge, seize, restrict", func(o *bind.TransactOpts) (*types.Transaction, error) {
		return d.token.Pledge(o, d.nextID(), d.bob.addr, d.bank.addr, big.NewInt(100))
	}, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return d.token.Seize(o, d.nextID(), d.carol.addr, big.NewInt(120))
	}, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return d.token.Restrict(o, d.nextID(), d.alice.addr, 300, big.NewInt(50))
	}); err != nil {
		return err
	}
	d.balances()

	return d.checkTotals()
}

func (d *demo) setup() error {
	call := &bind.CallOpts{Context: d.ctx}
	for _, a := range []struct {
		agent       account
		institution [32]byte
	}{{d.agentA, instA}, {d.agentB, instB}} {
		current, err := d.token.AgentInstitution(call, a.agent.addr)
		if err != nil {
			return err
		}
		if current == a.institution {
			fmt.Printf("  · %s 에이전트 %s (이미 지정됨)\n", text32(a.institution), a.agent.name)
			continue
		}
		if err := d.send(d.operator, "setAgent "+a.agent.name, func(o *bind.TransactOpts) (*types.Transaction, error) {
			return d.token.SetAgent(o, a.agent.addr, a.institution)
		}); err != nil {
			return err
		}
	}
	for _, inv := range []investor{d.alice, d.bob, d.carol} {
		current, err := d.registry.InstitutionOf(call, inv.addr)
		if err != nil {
			return err
		}
		if current != ([32]byte{}) {
			fmt.Printf("  · %s → %s (이미 등록됨)\n", inv.name, text32(current))
			continue
		}
		if err := d.send(d.operator, "register "+inv.name, func(o *bind.TransactOpts) (*types.Transaction, error) {
			return d.registry.Register(o, inv.addr, crypto.Keccak256Hash([]byte("investor-"+inv.name)), inv.institution)
		}); err != nil {
			return err
		}
	}
	return nil
}

type txFunc func(*bind.TransactOpts) (*types.Transaction, error)

// send submits the transactions from one account back to back, then waits until all are in a block.
func (d *demo) send(from account, label string, fns ...txFunc) error {
	txs := make([]*types.Transaction, 0, len(fns))
	for _, fn := range fns {
		opts, err := d.opts(from)
		if err != nil {
			return err
		}
		tx, err := fn(opts)
		if err != nil {
			if revert, ok := chain.DecodeRevert(err, d.tokenABI); ok {
				return fmt.Errorf("%s: %s", label, revert.Format(d.format))
			}
			return fmt.Errorf("%s: %w", label, err)
		}
		d.nonces[from.addr]++
		txs = append(txs, tx)
	}
	for _, tx := range txs {
		receipt, err := bind.WaitMined(d.ctx, d.client, tx)
		if err != nil {
			return err
		}
		if receipt.Status != types.ReceiptStatusSuccessful {
			return fmt.Errorf("%s: tx %s reverted", label, tx.Hash().Hex())
		}
		fmt.Printf("  ✓ 블록 %-5d %s  %s  (가스 %s, 가스비 0)\n",
			receipt.BlockNumber, shortHash(tx.Hash()), d.describe(tx), commas(new(big.Int).SetUint64(receipt.GasUsed)))
	}
	return nil
}

// expectReject runs a call that must fail. The node refuses it during gas estimation,
// so nothing is broadcast and the instruction id stays unused.
func (d *demo) expectReject(from account, wantError string, fn txFunc) error {
	opts, err := d.opts(from)
	if err != nil {
		return err
	}
	tx, err := fn(opts)
	if err == nil {
		d.nonces[from.addr]++
		return fmt.Errorf("거절되어야 할 요청이 전송됐습니다: %s", tx.Hash().Hex())
	}
	revert, ok := chain.DecodeRevert(err, d.tokenABI)
	if !ok {
		return fmt.Errorf("예상한 revert가 아닙니다: %w", err)
	}
	if revert.Name != wantError {
		return fmt.Errorf("%s를 예상했지만 %s", wantError, revert.Format(d.format))
	}
	fmt.Printf("  ✗ 노드가 전송 전에 거절: %s\n", revert.Format(d.format))
	return nil
}

func (d *demo) opts(from account) (*bind.TransactOpts, error) {
	opts, err := bind.NewKeyedTransactorWithChainID(from.key, d.chainID)
	if err != nil {
		return nil, err
	}
	if _, seen := d.nonces[from.addr]; !seen {
		nonce, err := d.client.PendingNonceAt(d.ctx, from.addr)
		if err != nil {
			return nil, err
		}
		d.nonces[from.addr] = nonce
	}
	opts.Context = d.ctx
	opts.Nonce = new(big.Int).SetUint64(d.nonces[from.addr])
	// A legacy transaction with zero gas price; the network runs with --min-gas-price=0.
	opts.GasPrice = big.NewInt(0)
	return opts, nil
}

// describe decodes the call data so the log shows which operation each transaction ran.
func (d *demo) describe(tx *types.Transaction) string {
	data := tx.Data()
	if len(data) < 4 {
		return "?"
	}
	parsed := d.tokenABI
	method, err := parsed.MethodById(data[:4])
	if err != nil {
		registryABI, abiErr := contracts.IdentityRegistryMetaData.GetAbi()
		if abiErr != nil {
			return "?"
		}
		if method, err = registryABI.MethodById(data[:4]); err != nil {
			return "?"
		}
	}
	args, err := method.Inputs.Unpack(data[4:])
	if err != nil {
		return method.Name
	}
	out := method.Name + "("
	for i, a := range args {
		if i > 0 {
			out += ", "
		}
		if method.Inputs[i].Name == "investorId" {
			out += "…"
			continue
		}
		out += d.format(a)
	}
	return out + ")"
}

func (d *demo) nextID() [32]byte {
	d.seq++
	return bytes32(fmt.Sprintf("%s-%02d", d.run, d.seq))
}

func (d *demo) step(number, title string) {
	fmt.Printf("\n[%s] %s\n", number, title)
}

func (d *demo) checkTotals() error {
	call := &bind.CallOpts{Context: d.ctx}
	supply, err := d.token.TotalSupply(call)
	if err != nil {
		return err
	}
	sumWallets := new(big.Int)
	for _, inv := range []investor{d.alice, d.bob, d.carol} {
		b, err := d.token.BalanceOf(call, inv.addr)
		if err != nil {
			return err
		}
		sumWallets.Add(sumWallets, b)
	}
	sumInstitutions := new(big.Int)
	for _, inst := range [][32]byte{instA, instB} {
		b, err := d.token.InstitutionBalance(call, inst)
		if err != nil {
			return err
		}
		sumInstitutions.Add(sumInstitutions, b)
	}
	fmt.Printf("\n[검증] 총발행 %s = 지갑 합계 %s = 기관 합계 %s\n", commas(supply), commas(sumWallets), commas(sumInstitutions))
	if supply.Cmp(sumWallets) != 0 || supply.Cmp(sumInstitutions) != 0 {
		return errors.New("총량이 맞지 않습니다")
	}
	fmt.Println("  ✓ 일치")
	return nil
}
