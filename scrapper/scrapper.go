package scrapper

import (
	"encoding/csv"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/PuerkitoBio/goquery"
)

type extractedJob struct {
	id       string
	title    string
	location string
	salary   string
	summary  string
	company  string
}

// Scrape
func Scrape(term string) {
	var baseURL string = "https://www.saramin.co.kr/zf_user/search/recruit?&searchword=" + term

	var jobs []extractedJob
	c := make(chan []extractedJob)
	totalPages := getPages(baseURL)

	for i := 1; i <= totalPages; i++ {
		go getPage(baseURL, i, c)
	}

	for i := 1; i <= totalPages; i++ {
		extractedJob := <-c
		jobs = append(jobs, extractedJob...)
	}

	//writeJobCsv(jobs)

	var wg sync.WaitGroup
	wg.Add(1)

	// CSV 파일 쓰기를 고루틴으로 실행
	go func() {
		defer wg.Done()
		writeJobCsv(jobs)
	}()

	// main 함수가 바로 종료되지 않도록 고루틴 완료를 기다림
	wg.Wait()
	fmt.Println("Done, extracted", len(jobs))
}

func writeJobCsv(jobs []extractedJob) {
	file, err := os.Create("jobs.csv")
	checkErr(err)

	// UTF-8 BOM 추가 (Excel에서 한글 깨짐 방지)
	file.Write([]byte{0xEF, 0xBB, 0xBF})

	w := csv.NewWriter(file)
	defer w.Flush()

	headers := []string{"Id", "Title", "Location", "Summary", "Company"}

	Werr := w.Write(headers)
	checkErr(Werr)

	preJobIdUrl := "https://www.saramin.co.kr/zf_user/jobs/relay/view?rec_idx="
	for _, job := range jobs {
		jobSlice := []string{preJobIdUrl + job.id, job.title, job.location, job.salary, job.summary, job.company}
		jwErr := w.Write(jobSlice)
		checkErr(jwErr)
	}
}

func getPage(baseURL string, page int, mainC chan<- []extractedJob) {
	var jobs []extractedJob
	c := make(chan extractedJob)

	pageURL := baseURL + "&recruitPage=" + strconv.Itoa(page)
	fmt.Println("Requesting", pageURL)
	res, err := http.Get(pageURL)

	checkErr(err)
	checkCode(res)

	defer res.Body.Close()

	doc, err := goquery.NewDocumentFromReader(res.Body)
	checkErr(err)

	searchRecruit := doc.Find(".item_recruit")
	searchRecruit.Each(func(i int, s *goquery.Selection) {
		go extractJob(s, c)
	})

	for i := 0; i < searchRecruit.Length(); i++ {
		job := <-c
		jobs = append(jobs, job)
	}

	mainC <- jobs
}

func extractJob(s *goquery.Selection, c chan<- extractedJob) {
	id, _ := s.Attr("value")
	title := CleanString(s.Find(".job_tit>a").Text())
	location := CleanString(s.Find(".job_condition>span>a").Text())
	summary := CleanString(s.Find(".job_sector").Clone().ChildrenFiltered(".job_day").Remove().End().Text())
	company := CleanString(s.Find(".area_corp>strong>a").Text())
	//fmt.Println(id, title, location, summary, company)
	c <- extractedJob{
		id:       id,
		title:    title,
		location: location,
		summary:  summary,
		company:  company,
	}
}

func CleanString(str string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(str)), " ")
}

func getPages(baseURL string) int {
	pages := 0
	res, err := http.Get(baseURL)

	checkErr(err)
	checkCode(res)

	defer res.Body.Close()

	doc, err := goquery.NewDocumentFromReader(res.Body)
	checkErr(err)

	doc.Find(".pagination").Each(func(i int, s *goquery.Selection) {
		pages = s.Find("a").Length()
	})

	return pages
}

func checkErr(err error) {
	if err != nil {
		log.Fatalln(err)
	}
}

func checkCode(res *http.Response) {
	if res.StatusCode != 200 {
		log.Fatalln("Request failed with Status:", res.StatusCode)
	}
}
