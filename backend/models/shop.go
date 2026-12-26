package models

import "time"

const (
	KeyWorkerAdvance = "worker_advance"
	KeyWIP           = "wip"
)

const (
	StatusQuote      = "penawaran"
	StatusWaitDP     = "menunggu_dp"
	StatusWaitDesign = "menunggu_desain"
	StatusProduction = "produksi"
	StatusReady      = "siap_kirim"
	StatusDone       = "selesai"
	StatusCancelled  = "dibatalkan"
)

const (
	DesignNone     = "belum"
	DesignWaiting  = "menunggu"
	DesignApproved = "disetujui"
	DesignRevise   = "revisi"
)

type Customer struct {
	ID           int64     `db:"id" json:"id"`
	BranchID     int64     `db:"branch_id" json:"branch_id"`
	Name         string    `db:"name" json:"name"`
	Organization string    `db:"organization" json:"organization"`
	Phone        string    `db:"phone" json:"phone"`
	Address      string    `db:"address" json:"address"`
	Notes        string    `db:"notes" json:"notes"`
	CreatedAt    time.Time `db:"created_at" json:"-"`
}

type Product struct {
	ID              int64  `db:"id" json:"id"`
	Name            string `db:"name" json:"name"`
	Category        string `db:"category" json:"category"`
	BasePrice       int64  `db:"base_price" json:"base_price"`
	LongSleeveExtra int64  `db:"long_sleeve_extra" json:"long_sleeve_extra"`
	HasSleeve       bool   `db:"has_sleeve" json:"has_sleeve"`
	DesignDays      int64  `db:"design_days" json:"design_days"`
	Fabric          string `db:"fabric" json:"fabric"`
	Description     string `db:"description" json:"description"`
	SizeExtrasJSON  string `db:"size_extras" json:"-"`
	TiersJSON       string `db:"tiers" json:"-"`
	OptionsJSON     string `db:"options" json:"-"`
	IsPublic        bool   `db:"is_public" json:"is_public"`
	IsActive        bool   `db:"is_active" json:"is_active"`

	SizeExtras map[string]int64 `db:"-" json:"size_extras"`
	Tiers      []Tier           `db:"-" json:"tiers"`
	Options    []Option         `db:"-" json:"options"`
	Steps      []ProductStep    `db:"-" json:"steps"`
}

type Tier struct {
	MinQty int64 `json:"min_qty"`
	Price  int64 `json:"price"`
}

type Option struct {
	Name  string `json:"name"`
	Kind  string `json:"kind"`
	Price int64  `json:"price"`
}

type ProductStep struct {
	ID        int64  `db:"id" json:"id"`
	ProductID int64  `db:"product_id" json:"-"`
	Position  int64  `db:"position" json:"position"`
	Name      string `db:"name" json:"name"`
	Wage      int64  `db:"wage" json:"wage"`
	Days      int64  `db:"days" json:"days"`
}

type Order struct {
	ID             int64     `db:"id" json:"id"`
	BranchID       int64     `db:"branch_id" json:"branch_id"`
	Number         string    `db:"number" json:"number"`
	CustomerID     int64     `db:"customer_id" json:"customer_id"`
	Status         string    `db:"status" json:"status"`
	OrderDate      string    `db:"order_date" json:"order_date"`
	Deadline       string    `db:"deadline" json:"deadline"`
	Notes          string    `db:"notes" json:"notes"`
	CustomerNote   string    `db:"customer_note" json:"customer_note"`
	Qty            int64     `db:"qty" json:"qty"`
	Subtotal       int64     `db:"subtotal" json:"subtotal"`
	Discount       int64     `db:"discount" json:"discount"`
	Total          int64     `db:"total" json:"total"`
	DPRequired     int64     `db:"dp_required" json:"dp_required"`
	Token          string    `db:"token" json:"token"`
	RequestKey     *string   `db:"request_key" json:"-"`
	DesignStatus   string    `db:"design_status" json:"design_status"`
	OverrideReason string    `db:"override_reason" json:"override_reason"`
	OverriddenBy   *int64    `db:"overridden_by" json:"overridden_by"`
	CancelReason   string    `db:"cancel_reason" json:"cancel_reason"`
	CreatedBy      *int64    `db:"created_by" json:"-"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
}

type Item struct {
	ID               int64  `db:"id" json:"id"`
	OrderID          int64  `db:"order_id" json:"order_id"`
	ProductID        int64  `db:"product_id" json:"product_id"`
	Name             string `db:"name" json:"name"`
	Mode             string `db:"mode" json:"mode"`
	OptionsJSON      string `db:"options" json:"-"`
	PriceOverride    int64  `db:"price_override" json:"price_override"`
	NamesJSON        string `db:"names" json:"-"`
	MeasurementsJSON string `db:"measurements" json:"-"`
	Note             string `db:"note" json:"note"`
	Qty              int64  `db:"qty" json:"qty"`
	Subtotal         int64  `db:"subtotal" json:"subtotal"`
	DeliveredQty     int64  `db:"delivered_qty" json:"delivered_qty"`

	Options      []Option      `db:"-" json:"options"`
	Names        []JerseyName  `db:"-" json:"names"`
	Measurements []Measurement `db:"-" json:"measurements"`
	Sizes        []ItemSize    `db:"-" json:"sizes"`
	Steps        []ItemStep    `db:"-" json:"steps"`
}

type ItemSize struct {
	ID        int64  `db:"id" json:"-"`
	ItemID    int64  `db:"item_id" json:"-"`
	Size      string `db:"size" json:"size"`
	Sleeve    string `db:"sleeve" json:"sleeve"`
	Qty       int64  `db:"qty" json:"qty"`
	UnitPrice int64  `db:"unit_price" json:"unit_price"`
}

type JerseyName struct {
	Name   string `json:"name"`
	Number string `json:"number"`
	Size   string `json:"size"`
	Sleeve string `json:"sleeve"`
}

// Measurement holds body sizes in centimetres.
type Measurement struct {
	Name     string `json:"name"`
	Chest    int64  `json:"chest"`
	Waist    int64  `json:"waist"`
	Shoulder int64  `json:"shoulder"`
	Length   int64  `json:"length"`
	Arm      int64  `json:"arm"`
	Sleeve   string `json:"sleeve"`
	Note     string `json:"note"`
}

type ItemStep struct {
	ID       int64  `db:"id" json:"id"`
	ItemID   int64  `db:"item_id" json:"item_id"`
	Position int64  `db:"position" json:"position"`
	Name     string `db:"name" json:"name"`
	Wage     int64  `db:"wage" json:"wage"`
	Done     int64  `db:"done" json:"done"`
	Rejects  int64  `db:"rejects" json:"rejects"`
}

type OrderFile struct {
	ID        int64      `db:"id" json:"id"`
	OrderID   int64      `db:"order_id" json:"-"`
	Version   int64      `db:"version" json:"version"`
	Filename  string     `db:"filename" json:"-"`
	Note      string     `db:"note" json:"note"`
	Status    string     `db:"status" json:"status"`
	Comment   string     `db:"comment" json:"comment"`
	DecidedAt *time.Time `db:"decided_at" json:"decided_at"`
	CreatedAt time.Time  `db:"created_at" json:"created_at"`
}

type Payment struct {
	ID            int64      `db:"id" json:"id"`
	OrderID       int64      `db:"order_id" json:"order_id"`
	BranchID      int64      `db:"branch_id" json:"-"`
	Date          string     `db:"pay_date" json:"date"`
	Amount        int64      `db:"amount" json:"amount"`
	ToDeposit     int64      `db:"to_deposit" json:"-"`
	ToReceivable  int64      `db:"to_receivable" json:"-"`
	CashAccountID int64      `db:"cash_account_id" json:"cash_account_id"`
	CashName      string     `db:"cash_name" json:"cash_name"`
	Kind          string     `db:"kind" json:"kind"`
	VoidedAt      *time.Time `db:"voided_at" json:"voided_at"`
}

type Delivery struct {
	ID          int64  `db:"id" json:"id"`
	OrderID     int64  `db:"order_id" json:"-"`
	Date        string `db:"delivery_date" json:"date"`
	Qty         int64  `db:"qty" json:"qty"`
	Gross       int64  `db:"gross" json:"gross"`
	Discount    int64  `db:"discount" json:"discount"`
	DepositUsed int64  `db:"deposit_used" json:"-"`
	Cost        int64  `db:"cost" json:"-"`
	Note        string `db:"note" json:"note"`
}

type Worker struct {
	ID       int64  `db:"id" json:"id"`
	BranchID int64  `db:"branch_id" json:"branch_id"`
	Name     string `db:"name" json:"name"`
	Phone    string `db:"phone" json:"phone"`
	IsActive bool   `db:"is_active" json:"is_active"`
}

type WorkLog struct {
	ID        int64      `db:"id" json:"id"`
	BranchID  int64      `db:"branch_id" json:"branch_id"`
	OrderID   int64      `db:"order_id" json:"order_id"`
	StepID    int64      `db:"step_id" json:"step_id"`
	WorkerID  int64      `db:"worker_id" json:"worker_id"`
	Date      string     `db:"work_date" json:"date"`
	Qty       int64      `db:"qty" json:"qty"`
	RejectQty int64      `db:"reject_qty" json:"reject_qty"`
	Rework    bool       `db:"rework" json:"rework"`
	Wage      int64      `db:"wage" json:"wage"`
	Amount    int64      `db:"amount" json:"amount"`
	Note      string     `db:"note" json:"note"`
	PayrollID *int64     `db:"payroll_id" json:"payroll_id"`
	VoidedAt  *time.Time `db:"voided_at" json:"voided_at"`
}

type Payroll struct {
	ID            int64  `db:"id" json:"id"`
	BranchID      int64  `db:"branch_id" json:"branch_id"`
	Number        string `db:"number" json:"number"`
	WorkerID      int64  `db:"worker_id" json:"worker_id"`
	WorkerName    string `db:"worker_name" json:"worker_name"`
	From          string `db:"period_from" json:"from"`
	To            string `db:"period_to" json:"to"`
	Date          string `db:"pay_date" json:"date"`
	Gross         int64  `db:"gross" json:"gross"`
	Deduction     int64  `db:"deduction" json:"deduction"`
	Net           int64  `db:"net" json:"net"`
	AdvanceAfter  *int64 `db:"advance_after" json:"-"`
	CashAccountID int64  `db:"cash_account_id" json:"-"`
}

type Material struct {
	ID       int64  `db:"id" json:"id"`
	Name     string `db:"name" json:"name"`
	Unit     string `db:"unit" json:"unit"`
	MinQty   int64  `db:"min_qty" json:"min_qty"`
	IsActive bool   `db:"is_active" json:"is_active"`
}

type MaterialMove struct {
	ID         int64  `db:"id" json:"id"`
	BranchID   int64  `db:"branch_id" json:"branch_id"`
	MaterialID int64  `db:"material_id" json:"material_id"`
	Date       string `db:"move_date" json:"date"`
	Kind       string `db:"kind" json:"kind"`
	Qty        int64  `db:"qty" json:"qty"`
	Value      int64  `db:"value" json:"value"`
	OrderID    *int64 `db:"order_id" json:"order_id"`
	Note       string `db:"note" json:"note"`
	Paid       int64  `db:"paid" json:"paid"`
	OnCredit   bool   `db:"on_credit" json:"on_credit"`
	Name       string `db:"material_name" json:"material_name"`
	Unit       string `db:"unit" json:"unit"`
}
