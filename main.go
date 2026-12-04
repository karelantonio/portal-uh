package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

type StateJson struct {
	ZoneID            int64    `json:"zoneid"`
	SessionID         string   `json:"sessionId"`
	AuthenticatedVia  string   `json:"authenticated_via"`
	UserName          string   `json:"userName"`
	StartTime         float64  `json:"startTime"`
	IPAddress         string   `json:"ipAddress"`
	MACAddress        string   `json:"macAddress"`
	PacketsIn         int64    `json:"packets_in"`
	PacketsOut        int64    `json:"packets_out"`
	BytesIn           int64    `json:"bytes_in"`
	BytesOut          int64    `json:"bytes_out"`
	LastAccessed      int64    `json:"last_accessed"`
	AccSessionTimeout string   `json:"acc_session_timeout"`
	IPAddresses       []string `json:"ipAddresses"`
	ClientState       string   `json:"clientState"`
}

var BaseUrl = "https://portal.uh.cu:8000/api/captiveportal/access/"

func main() {

	login := flag.Bool("login", false, "Log in with your user name and password")
	logout := flag.Bool("logout", false, "Log out from you current session. If login is specified this is done first")

	flag.Parse()

	if *logout {
		// Do the logout
		resp, err := http.Post(BaseUrl+"logoff", "application/x-www-form-urlencoded; charset=UTF-8", strings.NewReader("user=&password="))
		if err != nil {
			fmt.Fprintln(os.Stderr, "Could not make the request: ", resp)
			os.Exit(1)
		}
		if int(resp.StatusCode/100) != 2 {
			fmt.Println("Warning: did not receive success (code 2XX): ", resp.Status)
		}
	}

	if *login {
		// Do the login
	}

	// Check if user is logged in
	resp, err := http.Get(BaseUrl + "status")

	if err != nil {
		fmt.Fprintln(os.Stderr, "Could not make the request: ", err)
		os.Exit(1)
	}

	var outp StateJson
	if err := json.NewDecoder(resp.Body).Decode(&outp); err != nil {
		fmt.Fprint(os.Stderr, "Could not parse response: ", err)
		os.Exit(1)
	}

	if outp.ClientState != "AUTHORIZED" {
		fmt.Println("Usuario no autorizado: ", outp.ClientState)

	} else {

		fmt.Println("Usuario:           ", outp.UserName)
		fmt.Println("Dirección IP:      ", outp.IPAddress)
		fmt.Println("Dirección MAC:     ", outp.MACAddress)
		fmt.Println("Conectado:         ", time.Unix(int64(outp.StartTime), 0).Local().Format("2006-01-02, 15:04:05"))
		fmt.Println("Último acceso:     ", time.Unix(int64(outp.LastAccessed), 0).Local().Format("2006-01-02, 15:04:05"))
		fmt.Println("Bytes descargados: ", outp.BytesOut, "bytes,", int64(outp.BytesOut/(1024*1024)), "MiB")
		fmt.Println("Bytes subidos:     ", outp.BytesIn, "bytes,", int64(outp.BytesIn/(1024*1024)), "MiB")
	}
}
