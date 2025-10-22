package controllers

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/TheYoy/businessmodel-api/config"
    "github.com/TheYoy/businessmodel-api/models"
	"database/sql"
	"strconv"
)

// GetCompany godoc
// @Summary Get a new company
// @Description Get a company record in the database
// @Tags Company
// @Accept json
// @Produce json
// @Param company body models.Company true "Company Data"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /company [get]
func GetCompanys(c *gin.Context) {
    rows, err := config.DB.Query("exec sp_GetCompany")
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    defer rows.Close()

    companys := []models.Company{}
    for rows.Next() {
        var company models.Company
        if err := rows.Scan(&company.CompanyID,
			&company.NameCompany,
			&company.TaxID,
			&company.Address,
			&company.ProvinceID,
			&company.ProvinceDescription,
			&company.DistrictID,
			&company.DistrictDescription,
			&company.SubDistrictID,
			&company.SubDistrictDescription,
			&company.Phone,); err == nil {
				companys = append(companys, company)
			}
    }

	c.Header("ResponseCode", strconv.Itoa(http.StatusOK))
    c.Header("ResponseMessage", "Success")
	c.Header("ResponseDataSource", "method get api/company")

    c.JSON(http.StatusOK, companys)
}

// CreateCompany godoc
// @Summary Create a new company
// @Description Create a new company record in the database
// @Tags Company
// @Accept json
// @Produce json
// @Param company body models.Company true "Company Data"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /company [post]
func CreateCompany(c *gin.Context) {
    var newCompany models.Company
    if err := c.ShouldBindJSON(&newCompany); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

	var newID int64
	err := config.DB.QueryRow(
		"EXEC sp_InsertCompany @sNameCompany, @sTaxID, @sAddress, @nProvinceID, @sProvinceDescription, @nDistrictID, @sDistrictDescription, @nSubDistrictID, @sSubDistrictDescription, @sPhone",
		sql.Named("sNameCompany", newCompany.NameCompany),
		sql.Named("sTaxID", newCompany.TaxID),
		sql.Named("sAddress", newCompany.Address),
		sql.Named("nProvinceID", newCompany.ProvinceID),
		sql.Named("sProvinceDescription", newCompany.ProvinceDescription),
		sql.Named("nDistrictID", newCompany.DistrictID),
		sql.Named("sDistrictDescription", newCompany.DistrictDescription),
		sql.Named("nSubDistrictID", newCompany.SubDistrictID),
		sql.Named("sSubDistrictDescription", newCompany.SubDistrictDescription),
		sql.Named("sPhone", newCompany.Phone),
	).Scan(&newID)

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

	c.Header("ResponseCode", strconv.Itoa(http.StatusOK))
    c.Header("ResponseMessage", "Success")
	c.Header("ResponseDataSource", "method post api/company")

    c.JSON(http.StatusOK, gin.H{
		"message": "Success",
        "companyID": newID,
    })
}