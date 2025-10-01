package modeles

import (
	"OutPos/common"
	"database/sql"
	"fmt"
	_ "github.com/denisenkom/go-mssqldb"
	//"strconv"
	//"reflect"
	//"strings"
	//"time"
)

// Invoice
type InvoiceItem struct {
	Sno   string
	Price float32
	Cdate string
}

type InvoiceData struct {
	Total int32         `json:"total" binding:"required"`
	Rows  []InvoiceItem `json:"rows" binding:"required"`
	Price float32       `json:"price" binding:"required"`
}

func InvoiceSelect(Stdate, Eddate, Status string) InvoiceData {
	var tmps []InvoiceItem
	var Sno, Cdate, sqlparam string
	var Price, Tprice float32
	var counts int32
	if Status != "9" {
		sqlparam = " WHERE [Status]='" + Status + "'"
	} else {
		sqlparam = " WHERE 1=1"
	}

	if Stdate != "" && Eddate != "" {
		sqlparam += " AND Cdate BETWEEN '" + Stdate + "' AND '" + Eddate + " 23:59:59'"
	}

	sqlstring := `SELECT [Sno],[Price],FORMAT([Cdate], 'yyyy-MM-dd HH:mm:ss') [Cdate] FROM [MSales]` + sqlparam
	fmt.Println(sqlstring)

	db, _ := sql.Open("mssql", common.Posconnection)
	defer db.Close()
	rows, _ := db.Query(sqlstring)
	for rows.Next() {
		err := rows.Scan(&Sno, &Price, &Cdate)
		if err != nil {
			fmt.Println(err)
		} else {
			tmp := InvoiceItem{Sno, Price, Cdate}
			tmps = append(tmps, tmp)
			counts++
			Tprice += Price
		}
	}
	var result InvoiceData
	result.Total = counts
	result.Price = Tprice
	result.Rows = tmps
	//
	fmt.Println(result)
	return result

}

// transcate
type Transcate struct {
	Sno    string
	MB001  string
	MB002  string
	MB003  string
	MB004  string
	Quty   float32
	Price  float32
	Tprice float32
	Cdate  string
}

type TranscateData struct {
	Total int32       `json:"total" binding:"required"`
	Rows  []Transcate `json:"rows" binding:"required"`
	Price float32     `json:"price" binding:"required"`
}

func TranscateSelect(Stdate, Eddate, MB1, MB2 string) TranscateData {
	var tmps []Transcate
	var Sno, MB001, MB002, MB003, MB004, Cdate, sqlparam string
	var Quty, Price, Tprice, allprice float32
	var counts int32
	if Stdate != "" && Eddate != "" {
		if sqlparam == "" {
			sqlparam += " Cdate BETWEEN '" + Stdate + "' AND '" + Eddate + " 23:59:59'"
		} else {
			sqlparam += " AND Cdate BETWEEN '" + Stdate + "' AND '" + Eddate + " 23:59:59'"
		}
	}
	if MB1 != "" {
		if sqlparam == "" {
			sqlparam += " MB001 LIKE '" + MB1 + "%'"
		} else {
			sqlparam += " AND MB001 LIKE '" + MB1 + "%'"
		}
	}
	if MB2 != "" {
		if sqlparam == "" {
			sqlparam += " MB002 LIKE '%" + MB2 + "%'"
		} else {
			sqlparam += " AND MB002 LIKE '%" + MB2 + "%'"
		}
	}
	if sqlparam != "" {
		sqlparam = " WHERE" + sqlparam
	}
	sqlstring := `SELECT a.[Sno],a.[MB001],[MB002],[MB003],[MB004],[Quty],a.[Price]
      	,[Tprice],FORMAT([Cdate], 'yyyy-MM-dd HH:mm:ss') [Cdate]
  		FROM [TSales] a inner join Products b on a.MB001=b.MB001 inner join [MSales] c on a.Sno=c.Sno` + sqlparam
	fmt.Println(sqlstring)

	db, _ := sql.Open("mssql", common.Posconnection)
	defer db.Close()
	rows, _ := db.Query(sqlstring)
	for rows.Next() {
		err := rows.Scan(&Sno, &MB001, &MB002, &MB003, &MB004, &Quty, &Price, &Tprice, &Cdate)
		if err != nil {
			fmt.Println(err)
		} else {
			tmp := Transcate{Sno, MB001, MB002, MB003, MB004, Quty, Price, Tprice, Cdate}
			tmps = append(tmps, tmp)
			counts++
			allprice += Tprice
		}
	}
	var result TranscateData
	result.Total = counts
	result.Price = allprice
	result.Rows = tmps
	//
	fmt.Println(result)
	return result

}

// master display
type ProductItem struct {
	MB001 string
	MB002 string
	MB003 string
	MB004 string
	MB064 float32
	MB051 float32
}

// 所有商品
func ViewAll() *[]ProductItem {
	var tmps []ProductItem
	var MB001, MB002, MB003, MB004 string
	var MB064, MB051 float32

	sqlstring := "SELECT [MB001],[MB002],[MB003],[MB004],[MB064],[MB051] FROM [Products]"
	db, _ := sql.Open("mssql", common.Posconnection)
	defer db.Close()
	rows, _ := db.Query(sqlstring)
	for rows.Next() {
		err := rows.Scan(&MB001, &MB002, &MB003, &MB004, &MB064, &MB051)
		if err != nil {
			fmt.Println(err)
		} else {
			tmp := ProductItem{MB001, MB002, MB003, MB004, MB064, MB051}
			tmps = append(tmps, tmp)
		}
	}
	//
	fmt.Println(tmps)
	return &tmps
}

func ProductFilter(MB00_1, MB00_2 string) *[]ProductItem {
	var tmps []ProductItem
	var MB001, MB002, MB003, MB004, sqlwhere string
	var MB064, MB051 float32
	sqlstring := "SELECT [MB001],[MB002],[MB003],[MB004],[MB064],[MB051] FROM [Products]"
	if MB00_1 != "" {
		sqlwhere += " WHERE MB001='" + MB00_1 + "'"
	}
	if MB00_2 != "" {
		if sqlwhere != "" {
			sqlwhere += " and MB002='" + MB00_2 + "'"
		} else {
			sqlwhere += " WHERE MB002='" + MB00_2 + "'"
		}
	}
	sqlstring += sqlwhere
	fmt.Println(sqlstring)
	db, _ := sql.Open("mssql", common.Posconnection)
	defer db.Close()
	rows, _ := db.Query(sqlstring)
	for rows.Next() {
		err := rows.Scan(&MB001, &MB002, &MB003, &MB004, &MB064, &MB051)
		if err != nil {
			fmt.Println(err)
		} else {
			tmp := ProductItem{MB001, MB002, MB003, MB004, MB064, MB051}
			tmps = append(tmps, tmp)
		}
	}
	//
	fmt.Println(tmps)
	return &tmps
}

// buy item list
type BuyItem struct {
	MB001 string  //品號
	MB064 float32 //數量
	MB051 float32 //單價
	MB065 float32 //金額
}

// send insert by items
type ItemList struct {
	Sno   string    `json:"sno" binding:"required"` //發票編號
	Total int       `json:"total" binding:"required"`
	Rows  []BuyItem `json:"rows" binding:"required"`
}

// 新增發票
func InsertInvoice(list ItemList) string {
	fmt.Println("list:")
	fmt.Println(list)
	var Tprice float32
	if len(list.Rows) > 0 {
		sqlstring := "INSERT INTO [TSales] ([Sno],[MB001],[Quty],[Price],[Tprice]) VALUES(?,?,?,?,?)"

		db, _ := sql.Open("mssql", common.Posconnection)
		tx, err := db.Begin()
		if err != nil {
			fmt.Println("failed to begin transaction:", err)
			return ""
		}
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
				db.Close()
				fmt.Println(r)
			} else if err != nil {
				tx.Rollback()
				db.Close()
			}
		}()

		for _, item := range list.Rows {
			//新增交易明細
			tx.Exec(sqlstring, list.Sno, item.MB001, item.MB064, item.MB051, item.MB065)
			//更新庫存數
			tx.Exec("Update [Products] SET [MB064]=[MB064]-? where [MB001]=?", item.MB064, item.MB001)
			Tprice += item.MB065
		}
		//新增交易主檔
		row, _ := tx.Exec("INSERT INTO [MSales] ([Sno],[Price]) VALUES(?,?)", list.Sno, Tprice)
		fmt.Println(row.RowsAffected())
		err = tx.Commit()
		if err != nil {
			fmt.Println("failed to commit transaction: %w", err)
			return "err"
		}
	}
	msg := "OK"
	return msg
}

// destory buy item list
type DBuyItem struct {
	MB002  string  //品名
	MB064  float32 //數量
	MB051  float32 //單價
	MB065  float32 //金額
	Tprice float32 //總價
}

// 刪除發票List
func DestroyList(Sno string) []DBuyItem {
	var tmps []DBuyItem
	var MB002 string                        //品號
	var MB064, MB051, MB065, Tprice float32 //金額

	sqlstring := `SELECT a.[Price],(SELECT [MB002] FROM [OutPos].[dbo].[Products] where [MB001]=b.MB001) MB002
    ,b.[Quty],b.[Price],b.[Tprice] FROM [MSales] a inner join [TSales] b on a.Sno=b.Sno WHERE a.Sno=?`

	db, _ := sql.Open("mssql", common.Posconnection)
	defer db.Close()
	rows, _ := db.Query(sqlstring, Sno)

	for rows.Next() {
		err := rows.Scan(&Tprice, &MB002, &MB064, &MB051, &MB065)
		if err != nil {
			fmt.Println(err)
		} else {
			tmp := DBuyItem{MB002, MB064, MB051, MB065, Tprice}
			tmps = append(tmps, tmp)
		}
	}
	return tmps
}

// 刪除發票row := db.QueryRow(sqlstring, mig, invoice)
func DestroyCode(code, price string) string {
	//rprice, _ := strconv.ParseInt(price, 10, 32)

	var MB001, Quty string
	db1, _ := sql.Open("mssql", common.Posconnection)
	defer db1.Close()
	rows1, _ := db1.Query("SELECT [MB001],[Quty] FROM [TSales] where [Sno]=?", code)

	db, _ := sql.Open("mssql", common.Posconnection)
	tx, err := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		} else if err != nil {
			tx.Rollback()
		}
		db.Close()
	}()

	//更新庫存
	for rows1.Next() {
		err := rows1.Scan(&MB001, &Quty)
		if err != nil {
			fmt.Println(err)
		} else {
			tx.Exec("Update [Products] SET [MB064]=[MB064]+"+Quty+" where [MB001]=?", MB001)
		}
	}
	//刪除發票主檔
	tx.Exec("Update MSales SET [Status]='0' WHERE Sno=?", code)
	//刪除發票明細檔
	//tx.Exec("Delete From TSales WHERE Sno=?", code)
	//加入發票作廢檔
	//tx.Exec("INSERT INTO [MisInvoice]([sno],[price]) VALUES(?,?)", code, rprice)
	err = tx.Commit()
	if err != nil {
		fmt.Println("failed to commit transaction:", err)
		return "err"
	}
	return "OK"
}
