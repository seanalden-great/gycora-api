package controllers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/seanalden-great/gycora-api/config"

)

// =========================================================================
// STRUKTUR DATA
// =========================================================================
type CheckoutRequest struct {
	AddressID      int     `json:"address_id"`
	ShippingMethod string  `json:"shipping_method"`
	UsePoints      int     `json:"use_points"`
	CartIDs        []int   `json:"cart_ids"`
	ShippingCost   float64 `json:"shipping_cost"`
	CourierCompany string  `json:"courier_company"`
	CourierType    string  `json:"courier_type"`
	DeliveryType   string  `json:"delivery_type"`
	PromoCode      string  `json:"promo_code"`
}

type CartItemData struct {
	CartID        int
	ProductID     int
	Quantity      int
	Color         sql.NullString
	Price         float64
	DiscountPrice sql.NullFloat64
	ProductName   string
}

// =========================================================================
// 1. POST: PROSES CHECKOUT (Db Transaction & Table Locking)
// =========================================================================
// func Checkout(w http.ResponseWriter, r *http.Request) {
// 	userID, err := getUserIDFromToken(r)
// 	if err != nil {
// 		http.Error(w, "Unauthorized", http.StatusUnauthorized)
// 		return
// 	}

// 	var req CheckoutRequest
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		http.Error(w, "Invalid payload", http.StatusBadRequest)
// 		return
// 	}

// 	if len(req.CartIDs) == 0 {
// 		http.Error(w, "No items selected for checkout", http.StatusBadRequest)
// 		return
// 	}

// 	// MEMULAI DATABASE TRANSACTION (Pengganti DB::transaction)
// 	tx, err := config.DB.Begin()
// 	if err != nil {
// 		http.Error(w, "Failed to start transaction", http.StatusInternalServerError)
// 		return
// 	}

// 	// -------------------------------------------------------------------------
// 	// 1. LOCK USER TABLE (Mencegah Double-Spending Poin)
// 	// Sama seperti: User::lockForUpdate()->find($user->id)
// 	// -------------------------------------------------------------------------
// 	var userEmail string
// 	var userPoint int
// 	var isMembership bool
// 	err = tx.QueryRow("SELECT email, point, is_membership FROM users WHERE id = ? FOR UPDATE", userID).
// 		Scan(&userEmail, &userPoint, &isMembership)
// 	if err != nil {
// 		tx.Rollback()
// 		http.Error(w, "Failed to lock user data", http.StatusInternalServerError)
// 		return
// 	}

// 	// -------------------------------------------------------------------------
// 	// 2. AMBIL DATA KERANJANG
// 	// -------------------------------------------------------------------------
// 	placeholders := make([]string, len(req.CartIDs))
// 	args := make([]interface{}, len(req.CartIDs)+1)
// 	args[0] = userID
// 	for i, id := range req.CartIDs {
// 		placeholders[i] = "?"
// 		args[i+1] = id
// 	}

// 	queryCart := fmt.Sprintf(`
// 		SELECT c.id, c.product_id, c.quantity, c.color, p.price, p.discount_price, p.name 
// 		FROM carts c
// 		JOIN products p ON c.product_id = p.id
// 		WHERE c.user_id = ? AND c.id IN (%s)
// 	`, strings.Join(placeholders, ","))

// 	rows, err := tx.Query(queryCart, args...)
// 	if err != nil {
// 		tx.Rollback()
// 		http.Error(w, "Failed to fetch cart items", http.StatusInternalServerError)
// 		return
// 	}

// 	var cartItems []CartItemData
// 	var totalAmount float64
// 	var totalQuantity int

// 	for rows.Next() {
// 		var item CartItemData
// 		rows.Scan(&item.CartID, &item.ProductID, &item.Quantity, &item.Color, &item.Price, &item.DiscountPrice, &item.ProductName)

// 		currentPrice := item.Price
// 		if item.DiscountPrice.Valid {
// 			currentPrice = item.DiscountPrice.Float64
// 		}

// 		totalAmount += currentPrice * float64(item.Quantity)
// 		totalQuantity += item.Quantity
// 		cartItems = append(cartItems, item)
// 	}
// 	rows.Close()

// 	if len(cartItems) == 0 {
// 		tx.Rollback()
// 		http.Error(w, "Cart items not found", http.StatusBadRequest)
// 		return
// 	}

// 	// -------------------------------------------------------------------------
// 	// 3. LOGIKA PROMO & POIN (Persis seperti Laravel)
// 	// -------------------------------------------------------------------------
// 	promoDiscountAmount := 0.0
// 	appliedPromoCode := ""

// 	// Catatan: Jika tabel promo_claims belum ada di DB Gycora, fitur ini dilewati saja dulu
// 	if req.PromoCode != "" {
// 		// Logika query promo_claims FOR UPDATE akan ada di sini
// 		// Untuk MVP Gycora saat ini, kita set diskon = 0 jika belum ada tabelnya
// 		appliedPromoCode = req.PromoCode
// 	}

// 	totalAfterPromo := math.Max(0, totalAmount-promoDiscountAmount)

// 	earnedPoints := 0
// 	if isMembership {
// 		earnedPoints = int(math.Floor(totalAmount / 100000))
// 	}

// 	pointsUsed := 0
// 	pointDiscountAmount := 0.0

// 	if req.UsePoints > 0 && isMembership {
// 		// Poin yang mau dipakai tidak boleh lebih dari poin yang dimiliki
// 		pointsUsed = int(math.Min(float64(req.UsePoints), float64(userPoint)))

// 		maxUsableDiscount := math.Min(float64(pointsUsed*1000), totalAfterPromo)
// 		pointDiscountAmount = maxUsableDiscount

// 		actualPointsDeducted := int(math.Floor(maxUsableDiscount / 1000))
// 		pointsUsed = actualPointsDeducted

// 		if pointsUsed > 0 {
// 			_, err = tx.Exec("UPDATE users SET point = point - ? WHERE id = ?", pointsUsed, userID)
// 			if err != nil {
// 				tx.Rollback()
// 				http.Error(w, "Failed to deduct points", http.StatusInternalServerError)
// 				return
// 			}
// 		}
// 	}

// 	// -------------------------------------------------------------------------
// 	// 4. BIAYA PENGIRIMAN & INSERT TRANSAKSI
// 	// -------------------------------------------------------------------------
// 	baseShippingRate := 0.0
// 	if req.ShippingMethod != "free" {
// 		baseShippingRate = req.ShippingCost
// 	}
// 	totalShippingCost := baseShippingRate * float64(totalQuantity)

// 	orderID := fmt.Sprintf("GYC-%s-%s", time.Now().Format("20060102"), generateRandomString(6))
// 	currentTime := time.Now().Format("2006-01-02 15:04:05")

// 	courierCompany := req.CourierCompany
// 	courierType := req.CourierType
// 	deliveryType := req.DeliveryType
// 	if req.ShippingMethod == "free" {
// 		courierCompany = "Internal"
// 		courierType = "Next Day"
// 		deliveryType = "later"
// 	}

// 	queryInsertTx := `
// 		INSERT INTO transactions (
// 			user_id, address_id, shipping_method, order_id, total_amount, shipping_cost, 
// 			courier_company, courier_type, delivery_type, status, point, points_used, 
// 			promo_code, promo_discount, created_at, updated_at
// 		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'pending', ?, ?, ?, ?, ?, ?)
// 	`
// 	resTx, err := tx.Exec(queryInsertTx,
// 		userID, req.AddressID, req.ShippingMethod, orderID, totalAmount, totalShippingCost,
// 		courierCompany, courierType, deliveryType, earnedPoints, pointsUsed,
// 		appliedPromoCode, promoDiscountAmount, currentTime, currentTime,
// 	)
// 	if err != nil {
// 		tx.Rollback()
// 		http.Error(w, "Failed to create transaction", http.StatusInternalServerError)
// 		return
// 	}
// 	transactionID, _ := resTx.LastInsertId()

// 	// -------------------------------------------------------------------------
// 	// 5. INSERT TRANSACTION DETAILS & LOCK PRODUCT STOCK
// 	// -------------------------------------------------------------------------
// 	for _, item := range cartItems {
// 		// Lock Produk (Mencegah produk dibeli orang lain di detik yang sama)
// 		var currentStock int
// 		err = tx.QueryRow("SELECT stock FROM products WHERE id = ? FOR UPDATE", item.ProductID).Scan(&currentStock)
// 		if err != nil || currentStock < item.Quantity {
// 			tx.Rollback()
// 			http.Error(w, fmt.Sprintf("Stock insufficient for product: %s", item.ProductName), http.StatusBadRequest)
// 			return
// 		}

// 		currentPrice := item.Price
// 		if item.DiscountPrice.Valid {
// 			currentPrice = item.DiscountPrice.Float64
// 		}

// 		color := ""
// 		if item.Color.Valid {
// 			color = item.Color.String
// 		}

// 		_, err = tx.Exec(`
// 			INSERT INTO transaction_details (transaction_id, product_id, color, quantity, price, created_at, updated_at)
// 			VALUES (?, ?, ?, ?, ?, ?, ?)
// 		`, transactionID, item.ProductID, color, item.Quantity, currentPrice, currentTime, currentTime)

// 		if err != nil {
// 			tx.Rollback()
// 			http.Error(w, "Failed to insert transaction details", http.StatusInternalServerError)
// 			return
// 		}

// 		// Potong stok utama
// 		_, err = tx.Exec("UPDATE products SET stock = stock - ? WHERE id = ?", item.Quantity, item.ProductID)
// 		if err != nil {
// 			tx.Rollback()
// 			http.Error(w, "Failed to update product stock", http.StatusInternalServerError)
// 			return
// 		}
// 		// Catatan: Jika tabel product_stocks (FIFO batch) di-migrate ke Gycora, logikanya akan dieksekusi di sini.
// 	}

// 	// -------------------------------------------------------------------------
// 	// 6. BERSIHKAN KERANJANG
// 	// -------------------------------------------------------------------------
// 	queryDeleteCart := fmt.Sprintf("DELETE FROM carts WHERE user_id = ? AND id IN (%s)", strings.Join(placeholders, ","))
// 	_, err = tx.Exec(queryDeleteCart, args...)
// 	if err != nil {
// 		tx.Rollback()
// 		http.Error(w, "Failed to clear cart", http.StatusInternalServerError)
// 		return
// 	}

// 	// COMMIT SEMUA TRANSAKSI DATABASE
// 	tx.Commit()

// 	// -------------------------------------------------------------------------
// 	// 7. MOCK XENDIT INVOICE (Sistem Bayangan)
// 	// Karena kita belum ada akun Xendit, kita buat "URL Bohongan"
// 	// yang langsung mengarah ke halaman success di Next.js
// 	// -------------------------------------------------------------------------
// 	finalAmount := totalAmount + totalShippingCost - pointDiscountAmount - promoDiscountAmount
// 	externalID := fmt.Sprintf("PAY-%s", orderID)

// 	// NANTI: Jika akun sudah ada, Anda tinggal memasukkan Xendit SDK di blok ini.
// 	mockCheckoutUrl := fmt.Sprintf("http://localhost:3000/payment-success?external_id=%s&order_id=%s&amount=%f", externalID, orderID, finalAmount)

// 	w.WriteHeader(http.StatusCreated)
// 	json.NewEncoder(w).Encode(map[string]interface{}{
// 		"message":      "Checkout successful",
// 		"checkout_url": mockCheckoutUrl,
// 		"order_id":     orderID,
// 	})
// }

// =========================================================================
// 1. POST: PROSES CHECKOUT (Db Transaction & Table Locking)
// =========================================================================
func Checkout(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req CheckoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}

	if len(req.CartIDs) == 0 {
		http.Error(w, "No items selected for checkout", http.StatusBadRequest)
		return
	}

	// MEMULAI DATABASE TRANSACTION 
	tx, err := config.DB.Begin()
	if err != nil {
		http.Error(w, "Failed to start transaction: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// -------------------------------------------------------------------------
	// 1. LOCK USER TABLE
	// [PERBAIKAN]: Gunakan isMembershipInt untuk menghindari error parsing TINYINT(1)
	// -------------------------------------------------------------------------
	var userEmail string
	var userPoint int
	var isMembershipInt int 
	err = tx.QueryRow("SELECT email, point, is_membership FROM users WHERE id = ? FOR UPDATE", userID).
		Scan(&userEmail, &userPoint, &isMembershipInt)
	if err != nil {
		tx.Rollback()
		http.Error(w, "Failed to lock user data: "+err.Error(), http.StatusInternalServerError)
		return
	}
	isMembership := isMembershipInt == 1

	// -------------------------------------------------------------------------
	// 2. AMBIL DATA KERANJANG
	// -------------------------------------------------------------------------
	placeholders := make([]string, len(req.CartIDs))
	args := make([]interface{}, len(req.CartIDs)+1)
	args[0] = userID
	for i, id := range req.CartIDs {
		placeholders[i] = "?"
		args[i+1] = id
	}

	// [PERBAIKAN]: Menghapus 'c.color' untuk mencegah error jika tabel carts Gycora belum punya kolom color
	queryCart := fmt.Sprintf(`
		SELECT c.id, c.product_id, c.quantity, p.price, p.discount_price, p.name 
		FROM carts c
		JOIN products p ON c.product_id = p.id
		WHERE c.user_id = ? AND c.id IN (%s)
	`, strings.Join(placeholders, ","))

	rows, err := tx.Query(queryCart, args...)
	if err != nil {
		tx.Rollback()
		http.Error(w, "Failed to fetch cart items: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var cartItems []CartItemData
	var totalAmount float64
	var totalQuantity int

	for rows.Next() {
		var item CartItemData
		// Hapus &item.Color dari parameter Scan
		err := rows.Scan(&item.CartID, &item.ProductID, &item.Quantity, &item.Price, &item.DiscountPrice, &item.ProductName)
		if err != nil {
			tx.Rollback()
			http.Error(w, "Error scanning cart row: "+err.Error(), http.StatusInternalServerError)
			return
		}

		currentPrice := item.Price
		if item.DiscountPrice.Valid {
			currentPrice = item.DiscountPrice.Float64
		}

		totalAmount += currentPrice * float64(item.Quantity)
		totalQuantity += item.Quantity
		cartItems = append(cartItems, item)
	}
	rows.Close()

	if len(cartItems) == 0 {
		tx.Rollback()
		http.Error(w, "Cart items not found", http.StatusBadRequest)
		return
	}

	// -------------------------------------------------------------------------
	// 3. LOGIKA PROMO & POIN 
	// -------------------------------------------------------------------------
	promoDiscountAmount := 0.0
	appliedPromoCode := ""

	if req.PromoCode != "" {
		appliedPromoCode = req.PromoCode
	}

	totalAfterPromo := math.Max(0, totalAmount-promoDiscountAmount)
	earnedPoints := 0
	if isMembership {
		earnedPoints = int(math.Floor(totalAmount / 100000))
	}

	pointsUsed := 0
	pointDiscountAmount := 0.0

	if req.UsePoints > 0 && isMembership {
		pointsUsed = int(math.Min(float64(req.UsePoints), float64(userPoint)))
		maxUsableDiscount := math.Min(float64(pointsUsed*1000), totalAfterPromo)
		pointDiscountAmount = maxUsableDiscount
		actualPointsDeducted := int(math.Floor(maxUsableDiscount / 1000))
		pointsUsed = actualPointsDeducted

		if pointsUsed > 0 {
			_, err = tx.Exec("UPDATE users SET point = point - ? WHERE id = ?", pointsUsed, userID)
			if err != nil {
				tx.Rollback()
				http.Error(w, "Failed to deduct points: "+err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}

	// -------------------------------------------------------------------------
	// 4. BIAYA PENGIRIMAN & INSERT TRANSAKSI
	// -------------------------------------------------------------------------
	baseShippingRate := 0.0
	if req.ShippingMethod != "free" {
		baseShippingRate = req.ShippingCost
	}
	totalShippingCost := baseShippingRate * float64(totalQuantity)

	orderID := fmt.Sprintf("GYC-%s-%s", time.Now().Format("20060102"), generateRandomString(6))
	currentTime := time.Now().Format("2006-01-02 15:04:05")

	courierCompany := req.CourierCompany
	courierType := req.CourierType
	deliveryType := req.DeliveryType
	if req.ShippingMethod == "free" {
		courierCompany = "Internal"
		courierType = "Next Day"
		deliveryType = "later"
	}

	queryInsertTx := `
		INSERT INTO transactions (
			user_id, address_id, shipping_method, order_id, total_amount, shipping_cost, 
			courier_company, courier_type, delivery_type, status, point, points_used, 
			promo_code, promo_discount, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'pending', ?, ?, ?, ?, ?, ?)
	`
	resTx, err := tx.Exec(queryInsertTx,
		userID, req.AddressID, req.ShippingMethod, orderID, totalAmount, totalShippingCost,
		courierCompany, courierType, deliveryType, earnedPoints, pointsUsed,
		appliedPromoCode, promoDiscountAmount, currentTime, currentTime,
	)
	if err != nil {
		tx.Rollback()
		http.Error(w, "Failed to create transaction: "+err.Error(), http.StatusInternalServerError)
		return
	}
	transactionID, _ := resTx.LastInsertId()

	// -------------------------------------------------------------------------
	// 5. INSERT TRANSACTION DETAILS & LOCK PRODUCT STOCK
	// -------------------------------------------------------------------------
	for _, item := range cartItems {
		var currentStock int
		err = tx.QueryRow("SELECT stock FROM products WHERE id = ? FOR UPDATE", item.ProductID).Scan(&currentStock)
		if err != nil || currentStock < item.Quantity {
			tx.Rollback()
			http.Error(w, fmt.Sprintf("Stock insufficient for product: %s", item.ProductName), http.StatusBadRequest)
			return
		}

		currentPrice := item.Price
		if item.DiscountPrice.Valid {
			currentPrice = item.DiscountPrice.Float64
		}

		color := ""
		if item.Color.Valid {
			color = item.Color.String
		}

		_, err = tx.Exec(`
			INSERT INTO transaction_details (transaction_id, product_id, color, quantity, price, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`, transactionID, item.ProductID, color, item.Quantity, currentPrice, currentTime, currentTime)

		if err != nil {
			tx.Rollback()
			http.Error(w, "Failed to insert transaction details: "+err.Error(), http.StatusInternalServerError)
			return
		}

		_, err = tx.Exec("UPDATE products SET stock = stock - ? WHERE id = ?", item.Quantity, item.ProductID)
		if err != nil {
			tx.Rollback()
			http.Error(w, "Failed to update product stock: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}

	// -------------------------------------------------------------------------
	// 6. BERSIHKAN KERANJANG
	// -------------------------------------------------------------------------
	queryDeleteCart := fmt.Sprintf("DELETE FROM carts WHERE user_id = ? AND id IN (%s)", strings.Join(placeholders, ","))
	_, err = tx.Exec(queryDeleteCart, args...)
	if err != nil {
		tx.Rollback()
		http.Error(w, "Failed to clear cart: "+err.Error(), http.StatusInternalServerError)
		return
	}

	tx.Commit()

	// -------------------------------------------------------------------------
	// 7. MOCK XENDIT INVOICE
	// -------------------------------------------------------------------------
	finalAmount := totalAmount + totalShippingCost - pointDiscountAmount - promoDiscountAmount
	externalID := fmt.Sprintf("PAY-%s", orderID)

	mockCheckoutUrl := fmt.Sprintf("http://localhost:3000/payment-success?external_id=%s&order_id=%s&amount=%f", externalID, orderID, finalAmount)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":      "Checkout successful",
		"checkout_url": mockCheckoutUrl,
		"order_id":     orderID,
	})
}

// =========================================================================
// 2. GET: BIAYA PENGIRIMAN (Mock Biteship)
// =========================================================================
type ShippingRateRequest struct {
	AddressID int   `json:"address_id"`
	CartIDs   []int `json:"cart_ids"`
}

func GetShippingRates(w http.ResponseWriter, r *http.Request) {
	_, err := getUserIDFromToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req ShippingRateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}

	// MOCK BITESIP: Kita mengembalikan JSON format statis seolah-olah ini dari Biteship
	mockRates := map[string]interface{}{
		"success": true,
		"pricing": []map[string]interface{}{
			{
				"courier_name":         "JNE",
				"courier_service_name": "REG",
				"price":                25000,
				"duration":             "2-3 days",
			},
			{
				"courier_name":         "Sicepat",
				"courier_service_name": "BEST",
				"price":                20000,
				"duration":             "1-2 days",
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(mockRates)
}
