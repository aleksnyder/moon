package api

import (
    "fmt"
    "time"
    "io/ioutil"
    "net/http"
    "encoding/json"
)

type PhasesResponse struct {
    ApiVersion   string `json:"apiversion"`
    Day          int `json:"day"`
    Month        int `json:"month"`
    NumPhases    int `json:"numphases"`
    PhaseData    []struct {
        Day        int    `json:"day"`
        Month      int `json:"month"`
        Phase      string `json:"phase"`
        Time       string `json:"time"`
        Year       int `json:"year"`
    } `json:"phasedata"`
    Year         int `json:"year"`
}

func Client() {
	now := time.Now().UTC()
	currentDate := now.Format("2006-01-02")
    resp, err := http.Get("https://aa.usno.navy.mil/api/moon/phases/date?date=" + currentDate + "&nump=4")
    if err != nil {
        fmt.Println("No response from API")
    }
    defer resp.Body.Close()
    body, err := ioutil.ReadAll(resp.Body)
    var result PhasesResponse
    if err := json.Unmarshal(body, &result); err != nil {
        fmt.Println(err)
    }

    for _, phase := range result.PhaseData {
        buildStartDate := time.Date(phase.Year, time.Month(phase.Month), phase.Day, 0, 0, 0, 0, time.Local)
    	startDate := buildStartDate.Format("January 02, 2006")

        phaseOutput := fmt.Sprintf("%s starts on %s at %s", phase.Phase, startDate, phase.Time)
        fmt.Println(phaseOutput)
    }
}

// PrettyPrint to print struct in a readable way
func PrettyPrint(i interface{}) string {
    s, _ := json.MarshalIndent(i, "", "\t")

    return string(s)

}
