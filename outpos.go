package main

import (
	"OutPos/common"
	"OutPos/modeles"
	"fmt"
	"github.com/gin-gonic/gin" // Import the Gin framework
	"io/ioutil"
	"net/http"
	"os" // Import the standard HTTP package for status codes
	"strings"
)

func startp() {
	tmp, tmp1 := common.GetCurrentTime()
	fmt.Println("This Date:", tmp, "This time:", tmp1)
	arg_counts := len(os.Args)
	fmt.Println("This Main Paramter Counts:", arg_counts)
	for i := 0; i < arg_counts; i++ {
		fmt.Println("This Main Paramter Values:", os.Args[i])
	}
	/*var wg sync.WaitGroup
	errmsg := "Err Test mail"
	if errmsg != "" {
		wg.Add(1)
		senderr := common.SendMailContex{"", MailTo, "GO A0101 Error", errmsg}
		go func() {
			defer wg.Done()
			gomail(senderr)
		}()
		wg.Wait()
	}*/
	fmt.Println("start web:Localhost:9090")
	r := gin.Default()
	r.Static("js/", "./js")
	r.GET("./", func(c *gin.Context) {
		tmp := c.Request.Header.Get("User-Agent")
		s := strings.Index(tmp, "(") + 1
		e := strings.Index(tmp, ")")
		tp := tmp[s:e]
		tps := strings.Split(tp, ";")
		fmt.Println(tps[0])
		switch tps[0] {
		case "Windows NT 5.0":
			tmp = "Win2K"
		case "Windows NT 5.1":
			tmp = "XP"
		case "Windows NT 6.0":
			tmp = "Vista"
		case "Windows NT 6.1":
			tmp = "Win7"
		case "Windows NT 6.2":
			tmp = "Win8"
		case "Windows NT 6.3":
			tmp = "Win81"
		default:
			tmp = tps[0]
		}
		fmt.Println(tmp, tps[1], tps[2])
		FileToHtmlContext(c, "master.html", nil)
	})
}

func FileToHtmlContext(c *gin.Context, filepath string, m map[string]string) {
	html := "Page 401 Not Find !!!!"
	url := c.Request.RequestURI
	counts := strings.LastIndex(url, "/")
	htext := url[:counts]
	url = "." + htext + "/views/" + filepath
	//fmt.Println("fiels:", url)
	contect, err := ioutil.ReadFile(url)
	if err == nil {
		html = string(contect)
		if m != nil {
			for key, value := range m {
				html = Paramtreplace(html, key, value)
				fmt.Println(key, value)
			}
		}
	} else {
		common.CheckErr(err)
	}
	c.Header("Content-Type", "text/html")
	c.String(200, html)
}

func Paramtreplace(filetext, key, value string) string {
	old := "{{." + key + "}}"
	return strings.Replace(filetext, old, value, -1)
}

func main() {
	// Create a new Gin router with default middleware (logger and recovery)
	r := gin.Default()
	r.Static("js/", "./js")
	r.Static("htmls/", "./htmls")
	r.GET("./", func(c *gin.Context) {
		FileToHtmlContext(c, "master.html", nil)
	})
	r.GET("index", func(c *gin.Context) {
		FileToHtmlContext(c, "master.html", nil)
	})
	r.GET("container", func(c *gin.Context) {
		result := modeles.ViewAll()
		c.JSON(200, result)
	})
	r.GET("productfilter", func(c *gin.Context) {
		MB001 := c.Query("MB001")
		MB002 := c.Query("MB002")
		fmt.Println("MB001:", MB001)
		fmt.Println("MB002:", MB002)
		result := modeles.ProductFilter(MB001, MB002)
		c.JSON(200, result)
	})
	r.POST("destroycode", func(c *gin.Context) {
		Sno := c.PostForm("Sno")
		Price := c.PostForm("Price")
		fmt.Println("Sno:", Sno)
		result := modeles.DestroyCode(Sno, Price)
		c.JSON(200, gin.H{"msg": result})
	})
	r.POST("insertinvoice", func(c *gin.Context) {
		var items modeles.ItemList
		if err := c.ShouldBindJSON(&items); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		} else {
			result := modeles.InsertInvoice(items)
			c.JSON(200, gin.H{"msg": result})
		}
	})
	r.POST("destroylist", func(c *gin.Context) {
		Sno := c.PostForm("Sno")
		fmt.Println("Sno:", Sno)
		result := modeles.DestroyList(Sno)
		fmt.Println(result)
		//c.JSON(200, gin.H{"total": 10, "rows": "ZZZ"})
		c.JSON(200, gin.H{"total": len(result), "rows": result})
	})

	r.GET("transcateselect", func(c *gin.Context) {

		Stdate := c.Query("Stdate")
		Eddate := c.Query("Eddate")
		MB001 := c.Query("MB001")
		MB002 := c.Query("MB002")
		result := modeles.TranscateSelect(Stdate, Eddate, MB001, MB002)
		fmt.Println(result)
		//c.JSON(200, gin.H{"total": 10, "rows": "ZZZ"})
		c.JSON(200, result)
	})
	r.GET("invoiceselect", func(c *gin.Context) {
		Stdate := c.Query("Stdate")
		Eddate := c.Query("Eddate")
		Status := c.Query("Type")
		result := modeles.InvoiceSelect(Stdate, Eddate, Status)
		fmt.Println(result)
		//c.JSON(200, gin.H{"total": 10, "rows": "ZZZ"})
		c.JSON(200, result)
	})

	r.Run(":8080")
}
