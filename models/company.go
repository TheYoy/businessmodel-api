package models

type Company struct {
	CompanyID           int `json:"companyID"`
    NameCompany         string `json:"nameCompany"`                 // sNameCompany
    TaxID               string `json:"taxID"`               // sTaxID
    Address             string `json:"address"`              // sAddress
    ProvinceID          int    `json:"provinceID"`          // nProvinceID
    ProvinceDescription string `json:"rovinceDescription"` // sProvinceDescription
    DistrictID          int    `json:"districtID"`          // nDistrictID
    DistrictDescription string `json:"districtDescription"` // sDistrictDescription
    SubDistrictID       int    `json:"subDistrictID"`      // nSubDistrictID
    SubDistrictDescription string `json:"subDistrictDescription"` // sSubDistrictDescription
    Phone               string `json:"phone"`                // sPhone
}