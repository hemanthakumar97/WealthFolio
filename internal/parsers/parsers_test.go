package parsers_test

import (
	"strings"
	"testing"
	"time"

	"github.com/hemanthakumar97/wealthfolio/internal/parsers"
)

const zerodhaCSV = `Symbol,ISIN,Exchange,Segment,Series,Trade Date,Trade Type,Auction,Quantity,Price,Trade ID,Order ID,Order Execution Time
RELIANCE,INE002A01018,NSE,EQ,EQ,2024-01-15,buy,,10,2500.00,TR001,ORD001,2024-01-15 10:30:00
INFY,INE009A01021,NSE,EQ,EQ,2024-01-20,sell,,5,1800.50,TR002,ORD002,2024-01-20 11:00:00`

const growwCSV = `Date,Folio Number,Scheme Name,Transaction Type,Units,NAV,Amount,ISIN,AMC
15-Jan-2024,1234567,HDFC Top 100 Fund - Growth,Purchase,100.000,750.5000,75050,INF179K01BB3,HDFC
20-Jan-2024,1234567,HDFC Top 100 Fund - Growth,Redemption,50.000,760.0000,38000,INF179K01BB3,HDFC`

func mustRows(t *testing.T, csv string) [][]string {
	t.Helper()
	r, err := parsers.LoadRows(strings.NewReader(csv), "test.csv")
	if err != nil {
		t.Fatalf("LoadRows: %v", err)
	}
	return r
}

func TestZerodhaDetectAndParse(t *testing.T) {
	rows := mustRows(t, zerodhaCSV)
	p, hdr, err := parsers.Detect(rows)
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if p.Name() != "Zerodha Tradebook" {
		t.Fatalf("parser name: got %q, want Zerodha Tradebook", p.Name())
	}

	out, errs := p.Parse(rows, hdr)
	if len(errs) != 0 {
		t.Fatalf("unexpected parse errors: %v", errs)
	}
	if len(out) != 2 {
		t.Fatalf("row count: got %d, want 2", len(out))
	}

	buy := out[0]
	if buy.TransactionType != "BUY" {
		t.Errorf("[0] type: got %q, want BUY", buy.TransactionType)
	}
	if buy.ISIN != "INE002A01018" {
		t.Errorf("[0] ISIN: got %q", buy.ISIN)
	}
	if buy.Quantity.String() != "10" {
		t.Errorf("[0] qty: got %s, want 10", buy.Quantity.String())
	}
	if buy.Platform != "ZERODHA" {
		t.Errorf("[0] platform: got %q", buy.Platform)
	}
	if buy.OrderID != "ORD001" {
		t.Errorf("[0] order_id: got %q", buy.OrderID)
	}

	sell := out[1]
	if sell.TransactionType != "SELL" {
		t.Errorf("[1] type: got %q, want SELL", sell.TransactionType)
	}
}

func TestGrowwDetectAndParse(t *testing.T) {
	rows := mustRows(t, growwCSV)
	p, hdr, err := parsers.Detect(rows)
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if p.Name() != "Groww Mutual Funds" {
		t.Fatalf("parser name: got %q, want Groww Mutual Funds", p.Name())
	}

	out, errs := p.Parse(rows, hdr)
	if len(errs) != 0 {
		t.Fatalf("unexpected parse errors: %v", errs)
	}
	if len(out) != 2 {
		t.Fatalf("row count: got %d, want 2", len(out))
	}

	buy := out[0]
	if buy.TransactionType != "BUY" {
		t.Errorf("[0] type: got %q, want BUY", buy.TransactionType)
	}
	if buy.AssetType != "MF" {
		t.Errorf("[0] asset_type: got %q, want MF", buy.AssetType)
	}
	if buy.Platform != "GROWW" {
		t.Errorf("[0] platform: got %q", buy.Platform)
	}
	if buy.ISIN != "INF179K01BB3" {
		t.Errorf("[0] ISIN: got %q", buy.ISIN)
	}
	if buy.Quantity.String() != "100" {
		t.Errorf("[0] units: got %s", buy.Quantity.String())
	}

	if out[1].TransactionType != "SELL" {
		t.Errorf("[1] type: got %q, want SELL", out[1].TransactionType)
	}
}

func TestUnknownFormatErrors(t *testing.T) {
	junk := [][]string{{"col1", "col2"}, {"a", "b"}}
	_, _, err := parsers.Detect(junk)
	if err == nil {
		t.Fatal("expected ErrNoParser, got nil")
	}
}

func TestIndMoneyOrderEmailInstrumentName(t *testing.T) {
	cases := []struct {
		name, subject, stock, want string
	}{
		{"multi-word fund name", "BUY order of ProShares UltraPro QQQ for $100 is successful", "ProShares UltraPro QQQ", "ProShares UltraPro QQQ"},
		{"single ticker", "Your order is successful", "TQQQ", "TQQQ"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			body := `<table>
<tr><td>Stock</td><td>` + c.stock + `</td></tr>
<tr><td>Amount</td><td>$100</td></tr>
<tr><td>Price</td><td>$60.86</td></tr>
<tr><td>Shares</td><td>1.63824</td></tr>
</table>`
			p := &parsers.IndMoneyOrderEmailParser{}
			out, errs := p.ParseEmail(body, "msg1", c.subject, time.Date(2026, 10, 23, 10, 0, 0, 0, time.UTC))
			if len(errs) > 0 || len(out) != 1 {
				t.Fatalf("ParseEmail: out=%d errs=%v", len(out), errs)
			}
			if out[0].InstrumentName != c.want {
				t.Errorf("InstrumentName: got %q, want %q", out[0].InstrumentName, c.want)
			}
		})
	}
}

func TestGrowwRedemptionEmail(t *testing.T) {
	bodies := map[string]string{
		"table": `<table><tr><td>FUND NAME</td><td>Nippon India Small Cap
   Fund Direct Growth</td></tr><tr><td>AMOUNT</td><td>₹50,000.00</td></tr>
<tr><td>NAV</td><td>205.7253</td></tr><tr><td>BANK ACCOUNT</td><td>KOTAK (XXXXXX1690)</td></tr></table>`,
		"divs": `<style>.nav{color:red}</style><div><p>Hello X</p><div>FUND NAME</div><div>Nippon India Small Cap
   Fund Direct Growth</div>` +
			`<div>AMOUNT</div><div>₹50,000.00</div><div>NAV</div><div>205.7253</div><div>BANK ACCOUNT</div></div>`,
		"nospace": `<span>FUND NAME</span><span>Nippon India Small Cap Fund Direct Growth</span><span>AMOUNT</span><span>₹50,000.00</span><span>NAV</span><span>205.7253</span>`,
	}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			p := &parsers.GrowwEmailParser{}
			out, errs := p.ParseEmail(body, "msg1", "Mutual fund: Redemption done", time.Date(2026, 12, 8, 19, 14, 0, 0, time.UTC))
			if len(errs) > 0 || len(out) != 1 {
				t.Fatalf("ParseEmail: out=%d errs=%v", len(out), errs)
			}
			tx := out[0]
			if tx.TransactionType != "SELL" || tx.InstrumentName != "Nippon India Small Cap Fund Direct Growth" ||
				tx.Quantity.String() != "243.043" || tx.Amount.String() != "50000" || tx.TransactionDate.Format("2006-01-02") != "2026-12-08" {
				t.Errorf("got type=%s name=%q qty=%s amount=%s date=%s", tx.TransactionType, tx.InstrumentName, tx.Quantity, tx.Amount, tx.TransactionDate)
			}
		})
	}
}
