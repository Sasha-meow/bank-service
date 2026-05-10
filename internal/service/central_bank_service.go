package service

import (
	"bank-service/internal/logger"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/beevik/etree"
)

type CentralBankService struct {
	bankMargin float64
}

func NewCentralBankService(bankMargin float64) *CentralBankService {
	return &CentralBankService{
		bankMargin: bankMargin,
	}
}

// buildSOAPRequest строит тело SOAP-запроса
func (cbService *CentralBankService) buildSOAPRequest() string {
	fromDate := time.Now().AddDate(0, 0, -30).Format("2006-01-02")
	toDate := time.Now().Format("2006-01-02")
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
        <soap12:Envelope xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
            <soap12:Body>
                <KeyRate xmlns="http://web.cbr.ru/">
                    <fromDate>%s</fromDate>
                    <ToDate>%s</ToDate>
                </KeyRate>
            </soap12:Body>
        </soap12:Envelope>`, fromDate, toDate)
}

// sendRequest отсылает запрос в ЦБ
func (cbService *CentralBankService) sendRequest(soapRequest string) ([]byte, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	request, err := http.NewRequest(
		"POST",
		"https://www.cbr.ru/DailyInfoWebServ/DailyInfo.asmx",
		bytes.NewBuffer([]byte(soapRequest)),
	)
	if err != nil {
		return nil, err
	}

	request.Header.Set("Content-Type", "application/soap+xml; charset=utf-8")
	request.Header.Set("SOAPAction", "http://web.cbr.ru/KeyRate")

	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("unexpected status code: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", response.StatusCode)
	}

	rawBody, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	return rawBody, nil
}

// parseXMLResponse парсит ответ на запрос в ЦБ
func (cbService *CentralBankService) parseXMLResponse(rawBody []byte) (float64, error) {
	doc := etree.NewDocument()
	if err := doc.ReadFromBytes(rawBody); err != nil {
		return 0, fmt.Errorf("failed to parse XML: %w", err)
	}

	krElements := doc.FindElements("//diffgram/KeyRate/KR")
	if len(krElements) == 0 {
		return 0, errors.New("key rate data not found")
	}

	latestKR := krElements[0]
	rateElement := latestKR.FindElement("./Rate")
	if rateElement == nil {
		return 0, errors.New("rate tag not found")
	}

	rateStr := rateElement.Text()
	var rate float64
	if _, err := fmt.Sscanf(rateStr, "%f", &rate); err != nil {
		return 0, fmt.Errorf("failed to parse rate: %v", err)
	}

	logger.Info("successfully get central bank rate", logger.Rate(rate))

	rate += cbService.bankMargin
	logger.Info("result rate with bank margin", logger.Rate(rate))

	return rate, nil
}

// GetKeyRate запрашивает и возвращает ключевую ставку (+ маржа банка)
func (cbService *CentralBankService) GetKeyRate() (float64, error) {
	soapRequest := cbService.buildSOAPRequest()
	rawBody, err := cbService.sendRequest(soapRequest)
	if err != nil {
		return 0, logger.ErrorTechnical(err, logger.FailedToGetMsg("central bank rate"), nil)
	}

	return cbService.parseXMLResponse(rawBody)
}
