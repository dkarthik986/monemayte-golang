package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/karthik986/moneymate-go/internal/models"
	"github.com/karthik986/moneymate-go/internal/middleware"
	"github.com/karthik986/moneymate-go/internal/store"
)

func RegisterRoutes(router *gin.Engine, services store.Services, auth middleware.AuthMiddleware) {
	router.GET("/swagger-ui/*any", func(c *gin.Context) { c.Status(http.StatusNotImplemented) })
	router.GET("/v3/api-docs/*any", func(c *gin.Context) { c.Status(http.StatusNotImplemented) })

	authGroup := router.Group("/api/auth")
	{
		authGroup.POST("/login", func(c *gin.Context) {
			var req store.LoginRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			resp, err := services.Login(req)
			if err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, resp)
		})
		authGroup.POST("/logout", func(c *gin.Context) {
			if err := services.Logout(c.GetHeader("Authorization")); err != nil {
				c.JSON(http.StatusBadRequest, "Logout failed")
				return
			}
			c.Status(http.StatusOK)
		})
		authGroup.POST("/refresh-token", func(c *gin.Context) {
			var req store.TokenRefreshRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				c.Status(http.StatusUnauthorized)
				return
			}
			resp, err := services.RefreshToken(req.RefreshToken)
			if err != nil {
				c.Status(http.StatusUnauthorized)
				return
			}
			c.JSON(http.StatusOK, resp)
		})
	}

	api := router.Group("/api")
	api.Use(auth.RequireAuth())
	{
		registerUsers(api, services)
		registerOrganizations(api, services)
		registerBranches(api, services)
		registerMaster(api, services)
		registerLoans(api, services)
		registerExpenses(api, services)
		registerReports(api, services)
	}
}

func registerUsers(api *gin.RouterGroup, services store.Services) {
	group := api.Group("/users")
	group.GET("/getAll", func(c *gin.Context) {
		var users []models.User
		if err := services.Repos.DB.Preload("Role").Preload("Organization").Preload("Branch").
			Where("is_deleted = false").Find(&users).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		type userDTO struct {
			ID             uint64 `json:"id"`
			FullName       string `json:"fullName"`
			Email          string `json:"email"`
			MobileNumber   string `json:"mobileNumber"`
			Address        string `json:"address"`
			RoleID         uint64 `json:"roleId"`
			OrganizationID uint64 `json:"organizationId"`
			BranchID       *uint64 `json:"branchId"`
		}

		out := make([]userDTO, 0, len(users))
		for _, u := range users {
			out = append(out, userDTO{
				ID: u.ID, FullName: u.FullName, Email: u.Email, MobileNumber: u.MobileNumber,
				Address: u.Address, RoleID: u.RoleID, OrganizationID: u.OrganizationID, BranchID: u.BranchID,
			})
		}
		c.JSON(http.StatusOK, out)
	})
	group.GET("/:id", func(c *gin.Context) {
		var user models.User
		if err := services.Repos.DB.Preload("Role").Preload("Organization").Preload("Branch").First(&user, c.Param("id")).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"id":             user.ID,
			"fullName":       user.FullName,
			"email":          user.Email,
			"mobileNumber":   user.MobileNumber,
			"address":        user.Address,
			"roleId":         user.RoleID,
			"organizationId": user.OrganizationID,
			"branchId":       user.BranchID,
		})
	})
	group.POST("", func(c *gin.Context) {
		var req store.UserRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp, err := services.CreateUser(req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}
		c.JSON(http.StatusOK, resp)
	})
}

func registerOrganizations(api *gin.RouterGroup, services store.Services) {
	group := api.Group("/organizations")
	group.POST("/create", func(c *gin.Context) {
		var org models.Organization
		if err := c.ShouldBindJSON(&org); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		org.CreatedAt = time.Now()
		org.UpdatedAt = org.CreatedAt
		if err := services.Repos.DB.Create(&org).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"id":           org.ID,
			"name":         org.Name,
			"address":      org.Address,
			"mobileNumber": org.MobileNumber,
			"phoneNumber":  org.PhoneNumber,
			"email":        org.Email,
			"isActive":     org.IsActive,
		})
	})
	group.PUT("/update/:id", func(c *gin.Context) {
		var org models.Organization
		if err := services.Repos.DB.First(&org, c.Param("id")).Error; err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		var req struct {
			Name string `json:"name"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		org.Name = req.Name
		org.UpdatedAt = time.Now()
		if err := services.Repos.DB.Save(&org).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"id":           org.ID,
			"name":         org.Name,
			"address":      org.Address,
			"mobileNumber": org.MobileNumber,
			"phoneNumber":  org.PhoneNumber,
			"email":        org.Email,
			"isActive":     org.IsActive,
		})
	})
	group.GET("/getAll", func(c *gin.Context) {
		var orgs []models.Organization
		services.Repos.DB.Where("is_deleted = false").Find(&orgs)
		response := make([]gin.H, 0, len(orgs))
		for _, org := range orgs {
			response = append(response, gin.H{
				"id":           org.ID,
				"name":         org.Name,
				"address":      org.Address,
				"mobileNumber": org.MobileNumber,
				"phoneNumber":  org.PhoneNumber,
				"email":        org.Email,
				"isActive":     org.IsActive,
			})
		}
		c.JSON(http.StatusOK, response)
	})
	group.GET("/getAllActive", func(c *gin.Context) {
		var orgs []models.Organization
		services.Repos.DB.Where("is_deleted = false AND is_active = true").Find(&orgs)
		response := make([]gin.H, 0, len(orgs))
		for _, org := range orgs {
			response = append(response, gin.H{
				"id":           org.ID,
				"name":         org.Name,
				"address":      org.Address,
				"mobileNumber": org.MobileNumber,
				"phoneNumber":  org.PhoneNumber,
				"email":        org.Email,
				"isActive":     org.IsActive,
			})
		}
		c.JSON(http.StatusOK, response)
	})
	group.GET("/:id", func(c *gin.Context) {
		var org models.Organization
		if err := services.Repos.DB.First(&org, c.Param("id")).Error; err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"id":           org.ID,
			"name":         org.Name,
			"address":      org.Address,
			"mobileNumber": org.MobileNumber,
			"phoneNumber":  org.PhoneNumber,
			"email":        org.Email,
			"isActive":     org.IsActive,
		})
	})
	group.GET("/details/:id", func(c *gin.Context) {
		var org models.Organization
		if err := services.Repos.DB.Where("id = ? AND is_deleted = false", c.Param("id")).First(&org).Error; err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"id":           org.ID,
			"name":         org.Name,
			"address":      org.Address,
			"mobileNumber": org.MobileNumber,
			"phoneNumber":  org.PhoneNumber,
			"email":        org.Email,
			"isActive":     org.IsActive,
		})
	})
	group.DELETE("/delete/:id", func(c *gin.Context) {
		services.Repos.DB.Model(&models.Organization{}).Where("id = ?", c.Param("id")).Update("is_deleted", true)
		c.Status(http.StatusNoContent)
	})
}

func registerBranches(api *gin.RouterGroup, services store.Services) {
	group := api.Group("/branches")
	group.POST("", func(c *gin.Context) {
		var req struct {
			Name          string   `json:"name"`
			Address       string   `json:"address"`
			MobileNumber  string   `json:"mobileNumber"`
			PhoneNumber   string   `json:"phoneNumber"`
			Email         string   `json:"email"`
			OrganizationID uint64  `json:"organizationId"`
			BranchHeadIDs []uint64 `json:"branchHeadIds"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		var org models.Organization
		if err := services.Repos.DB.First(&org, req.OrganizationID).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Organization not found"})
			return
		}
		branch := models.Branch{
			Name: req.Name, Address: req.Address, MobileNumber: req.MobileNumber, PhoneNumber: req.PhoneNumber,
			Email: req.Email, OrganizationID: req.OrganizationID,
			AuditableColumns: models.AuditableColumns{CreatedAt: time.Now(), UpdatedAt: time.Now(), CreatedBy: 1},
		}
		if err := services.Repos.DB.Create(&branch).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		replaceBranchHeads(c, services, branch.ID, req.BranchHeadIDs)
		c.JSON(http.StatusOK, gin.H{"id": branch.ID, "name": branch.Name, "address": branch.Address, "mobileNumber": branch.MobileNumber, "phoneNumber": branch.PhoneNumber, "email": branch.Email, "organizationId": branch.OrganizationID, "branchHeadIds": req.BranchHeadIDs, "createdAt": branch.CreatedAt, "updatedAt": branch.UpdatedAt})
	})
	group.PUT("/:id", func(c *gin.Context) {
		var branch models.Branch
		if err := services.Repos.DB.First(&branch, c.Param("id")).Error; err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		var req struct {
			Name          string   `json:"name"`
			Address       string   `json:"address"`
			MobileNumber  string   `json:"mobileNumber"`
			PhoneNumber   string   `json:"phoneNumber"`
			Email         string   `json:"email"`
			OrganizationID uint64  `json:"organizationId"`
			BranchHeadIDs []uint64 `json:"branchHeadIds"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		var org models.Organization
		if err := services.Repos.DB.First(&org, req.OrganizationID).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Organization not found"})
			return
		}
		branch.Name = req.Name
		branch.Address = req.Address
		branch.MobileNumber = req.MobileNumber
		branch.PhoneNumber = req.PhoneNumber
		branch.Email = req.Email
		branch.OrganizationID = req.OrganizationID
		branch.UpdatedAt = time.Now()
		branch.UpdatedBy = 1
		services.Repos.DB.Save(&branch)
		replaceBranchHeads(c, services, branch.ID, req.BranchHeadIDs)
		c.JSON(http.StatusOK, gin.H{"id": branch.ID, "name": branch.Name, "address": branch.Address, "mobileNumber": branch.MobileNumber, "phoneNumber": branch.PhoneNumber, "email": branch.Email, "organizationId": branch.OrganizationID, "branchHeadIds": req.BranchHeadIDs, "createdAt": branch.CreatedAt, "updatedAt": branch.UpdatedAt})
	})
	group.GET("/organization/:orgId", func(c *gin.Context) {
		page := maxInt(queryInt(c, "page", 0), 0)
		size := maxInt(queryInt(c, "size", 20), 1)
		var items []models.Branch
		var total int64
		services.Repos.DB.Model(&models.Branch{}).Where("organization_id = ? AND is_deleted = false", c.Param("orgId")).Count(&total)
		services.Repos.DB.Where("organization_id = ? AND is_deleted = false", c.Param("orgId")).Offset(page * size).Limit(size).Find(&items)
		content := make([]gin.H, 0, len(items))
		for _, item := range items {
			var heads []models.BranchHead
			services.Repos.DB.Where("branch_id = ?", item.ID).Find(&heads)
			headIDs := make([]uint64, 0, len(heads))
			for _, head := range heads {
				headIDs = append(headIDs, head.UserID)
			}
			content = append(content, gin.H{"id": item.ID, "name": item.Name, "address": item.Address, "mobileNumber": item.MobileNumber, "phoneNumber": item.PhoneNumber, "email": item.Email, "organizationId": item.OrganizationID, "branchHeadIds": headIDs, "createdAt": item.CreatedAt, "updatedAt": item.UpdatedAt})
		}
		c.JSON(http.StatusOK, pageResponse(content, page, size, total))
	})
	group.PATCH("/:branchId/heads", func(c *gin.Context) {
		var req struct{ BranchHeadIDs []uint64 `json:"branchHeadIds"` }
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		branchID, _ := strconv.ParseUint(c.Param("branchId"), 10, 64)
		if len(req.BranchHeadIDs) == 0 {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "No valid branch heads found"})
			return
		}
		replaceBranchHeads(c, services, branchID, req.BranchHeadIDs)
		var branch models.Branch
		services.Repos.DB.First(&branch, branchID)
		c.JSON(http.StatusOK, gin.H{"id": branch.ID, "name": branch.Name, "address": branch.Address, "mobileNumber": branch.MobileNumber, "phoneNumber": branch.PhoneNumber, "email": branch.Email, "organizationId": branch.OrganizationID, "branchHeadIds": req.BranchHeadIDs, "createdAt": branch.CreatedAt, "updatedAt": branch.UpdatedAt})
	})
}

func registerMaster(api *gin.RouterGroup, services store.Services) {
	registerSimpleCRUD(api.Group("/agents"), services, &models.Agent{}, "agents")
	registerSimpleCRUD(api.Group("/consultants"), services, &models.Consultant{}, "consultants")
	registerSimpleCRUD(api.Group("/mechanics"), services, &models.Mechanic{}, "mechanics")
	registerSimpleCRUD(api.Group("/showrooms"), services, &models.Showroom{}, "showrooms")
}

func registerSimpleCRUD(group *gin.RouterGroup, services store.Services, model interface{}, prefix string) {
	group.GET("/getAll", func(c *gin.Context) {
		rows := emptySliceFor(prefix)
		services.Repos.DB.Model(model).Where("is_deleted = false").Find(rows)
		c.JSON(http.StatusOK, rows)
	})
	group.GET("/getAllByOrganization", func(c *gin.Context) {
		rows := emptySliceFor(prefix)
		query := services.Repos.DB.Model(model).Where("is_deleted = false")
		if prefix != "showrooms" {
			query = query.Where("organization_id = ?", c.Query("organizationId"))
		}
		query.Find(rows)
		c.JSON(http.StatusOK, rows)
	})
	group.GET("/getAllByOrganizationAndBranch", func(c *gin.Context) {
		rows := emptySliceFor(prefix)
		query := services.Repos.DB.Model(model).Where("is_deleted = false")
		if prefix != "showrooms" {
			query = query.Where("organization_id = ? AND branch_id = ?", c.Query("organizationId"), c.Query("branchId"))
		}
		query.Find(rows)
		c.JSON(http.StatusOK, rows)
	})
	group.GET("/getById/:id", func(c *gin.Context) {
		instance := emptyItemFor(prefix)
		if err := services.Repos.DB.Model(model).Where("id = ? AND is_deleted = false", c.Param("id")).First(instance).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": singularName(prefix) + " not found"})
			return
		}
		c.JSON(http.StatusOK, instance)
	})
	group.POST("/create", func(c *gin.Context) {
		instance := emptyItemFor(prefix)
		if err := c.ShouldBindJSON(instance); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		switch v := instance.(type) {
		case *models.Agent:
			v.CreatedAt, v.UpdatedAt = time.Now(), time.Now()
		case *models.Consultant:
			v.CreatedAt, v.UpdatedAt = time.Now(), time.Now()
		case *models.Mechanic:
			v.CreatedAt, v.UpdatedAt = time.Now(), time.Now()
		case *models.Showroom:
			v.CreatedAt, v.UpdatedAt = time.Now(), time.Now()
		}
		if err := validateMasterRelations(services, prefix, instance); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if err := services.Repos.DB.Create(instance).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, instance)
	})
	group.PUT("/update/:id", func(c *gin.Context) {
		instance := emptyItemFor(prefix)
		if err := services.Repos.DB.Model(model).First(instance, c.Param("id")).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": singularName(prefix) + " not found"})
			return
		}
		if err := c.ShouldBindJSON(instance); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := validateMasterRelations(services, prefix, instance); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if err := services.Repos.DB.Save(instance).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, instance)
	})
	group.DELETE("/delete/:id", func(c *gin.Context) {
		services.Repos.DB.Model(model).Where("id = ?", c.Param("id")).Update("is_deleted", true)
		c.Status(http.StatusNoContent)
	})
}

func registerLoans(api *gin.RouterGroup, services store.Services) {
	group := api.Group("/loans")
	group.POST("/create", func(c *gin.Context) {
		var req store.LoanRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp, err := services.CreateLoan(req)
		if err != nil {
			if httpErr, ok := store.AsHTTPError(err); ok {
				c.JSON(httpErr.Status, gin.H{"error": httpErr.Message})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Loan creation failed"})
			return
		}
		c.JSON(http.StatusCreated, resp)
	})
	group.GET("/list", func(c *gin.Context) {
		page := maxInt(queryInt(c, "page", 1), 1)
		size := maxInt(queryInt(c, "size", 25), 1)
		var branchID *uint64
		if value := c.Query("branchId"); value != "" {
			parsed, _ := strconv.ParseUint(value, 10, 64)
			branchID = &parsed
		}
		var orgID *uint64
		if value := c.Query("organization"); value != "" {
			parsed, _ := strconv.ParseUint(value, 10, 64)
			orgID = &parsed
		}
		resp, err := services.GetLoanSummaries(branchID, orgID, page, size, false)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, resp)
	})
	group.GET("/closedList", func(c *gin.Context) {
		page := maxInt(queryInt(c, "page", 1), 1)
		size := maxInt(queryInt(c, "size", 25), 1)
		var branchID *uint64
		if value := c.Query("branchId"); value != "" {
			parsed, _ := strconv.ParseUint(value, 10, 64)
			branchID = &parsed
		}
		var orgID *uint64
		if value := c.Query("organization"); value != "" {
			parsed, _ := strconv.ParseUint(value, 10, 64)
			orgID = &parsed
		}
		resp, err := services.GetLoanSummaries(branchID, orgID, page, size, true)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, resp)
	})
	group.POST("/payInstallment", func(c *gin.Context) {
		var req store.InstallmentPaymentRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp, err := services.RecordInstallmentPayment(req)
		if err != nil {
			if httpErr, ok := store.AsHTTPError(err); ok {
				c.JSON(httpErr.Status, gin.H{"error": httpErr.Message})
				return
			}
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, resp)
	})
	group.GET("/:loanId/detail", func(c *gin.Context) {
		loanID, _ := strconv.ParseUint(c.Param("loanId"), 10, 64)
		resp, err := services.GetLoanDetail(loanID)
		if err != nil {
			if httpErr, ok := store.AsHTTPError(err); ok {
				c.JSON(httpErr.Status, gin.H{"error": httpErr.Message})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, resp)
	})
	group.POST("/:loanId/changeStatus", func(c *gin.Context) {
		var req store.ChangeLoanStatusRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		loanID, _ := strconv.ParseUint(c.Param("loanId"), 10, 64)
		resp, err := services.ChangeLoanStatus(loanID, req)
		if err != nil {
			if httpErr, ok := store.AsHTTPError(err); ok {
				c.JSON(httpErr.Status, gin.H{"error": httpErr.Message})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, resp)
	})
	group.GET("/search", func(c *gin.Context) {
		page := queryInt(c, "page", 0)
		if page <= 0 {
			page = 1
		}
		size := maxInt(queryInt(c, "size", 10), 1)
		resp, err := services.SearchLoans(c.Query("search"), page, size)
		if err != nil {
			if httpErr, ok := store.AsHTTPError(err); ok {
				c.JSON(httpErr.Status, gin.H{"error": httpErr.Message})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, resp)
	})
	group.DELETE("/delete/:loanId", func(c *gin.Context) {
		loanID, _ := strconv.ParseUint(c.Param("loanId"), 10, 64)
		if err := services.SoftDeleteLoan(loanID); err != nil {
			if httpErr, ok := store.AsHTTPError(err); ok {
				c.JSON(httpErr.Status, gin.H{"error": httpErr.Message})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete loan"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Loan deleted successfully"})
	})
}

func registerExpenses(api *gin.RouterGroup, services store.Services) {
	group := api.Group("/expenses")
	group.POST("", func(c *gin.Context) {
		var req store.ExpenseRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		tracker, err := services.CreateExpense(req)
		if err != nil {
			if httpErr, ok := store.AsHTTPError(err); ok {
				c.JSON(httpErr.Status, gin.H{"error": httpErr.Message})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, tracker)
	})
	group.GET("/list", func(c *gin.Context) {
		resp, err := services.GetExpenseTransactions(uint64(queryInt(c, "organization", 0)), uint64(queryInt(c, "branchId", 0)), maxInt(queryInt(c, "page", 1), 1), maxInt(queryInt(c, "size", 25), 1))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, resp)
	})
	group.GET("/summary", func(c *gin.Context) {
		resp, err := services.GetExpenseSummary(uint64(queryInt(c, "organization", 0)), uint64(queryInt(c, "branchId", 0)))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, resp)
	})
}

func registerReports(api *gin.RouterGroup, services store.Services) {
	group := api.Group("/reports")
	location := reportLocation(services.Config.AppTimezone)
	daily := func(c *gin.Context) {
		date := c.Query("date")
		at := time.Now().In(location)
		if date != "" {
			if parsed, err := time.ParseInLocation("2006-01-02", date, location); err == nil {
				at = parsed
			}
		}
		resp, err := services.GenerateDailyReports(at, true)
		if err != nil {
			message := err.Error()
			if strings.TrimSpace(message) == "" {
				message = "Daily report generation failed"
			}
			c.JSON(http.StatusInternalServerError, gin.H{
				"date":  at.Format("2006-01-02"),
				"error": message,
			})
			return
		}
		c.JSON(http.StatusOK, resp)
	}
	monthly := func(c *gin.Context) {
		date := c.Query("date")
		at := time.Now().In(location)
		if date != "" {
			if parsed, err := time.ParseInLocation("2006-01-02", date, location); err == nil {
				at = parsed
			}
		}
		resp, err := services.GenerateMonthlyReports(at, true)
		if err != nil {
			startDate := time.Date(at.Year(), at.Month(), 1, 0, 0, 0, 0, location)
			endDate := startDate.AddDate(0, 1, -1)
			message := err.Error()
			if strings.TrimSpace(message) == "" {
				message = "Monthly report generation failed"
			}
			c.JSON(http.StatusInternalServerError, gin.H{
				"startDate": startDate.Format("2006-01-02"),
				"endDate":   endDate.Format("2006-01-02"),
				"error":     message,
			})
			return
		}
		c.JSON(http.StatusOK, resp)
	}
	group.POST("/daily/send", daily)
	group.GET("/daily/send", daily)
	group.POST("/monthly/send", monthly)
	group.GET("/monthly/send", monthly)
}

func reportLocation(name string) *time.Location {
	if loc, err := time.LoadLocation(name); err == nil {
		return loc
	}
	return time.Local
}

func replaceBranchHeads(c *gin.Context, services store.Services, branchID uint64, userIDs []uint64) {
	services.Repos.DB.Where("branch_id = ?", branchID).Delete(&models.BranchHead{})
	if len(userIDs) == 0 {
		return
	}
	heads := make([]models.BranchHead, 0, len(userIDs))
	for _, userID := range userIDs {
		heads = append(heads, models.BranchHead{BranchID: branchID, UserID: userID})
	}
	services.Repos.DB.Create(&heads)
}

func emptySliceFor(prefix string) interface{} {
	switch prefix {
	case "agents":
		return &[]models.Agent{}
	case "consultants":
		return &[]models.Consultant{}
	case "mechanics":
		return &[]models.Mechanic{}
	default:
		return &[]models.Showroom{}
	}
}

func emptyItemFor(prefix string) interface{} {
	switch prefix {
	case "agents":
		return &models.Agent{}
	case "consultants":
		return &models.Consultant{}
	case "mechanics":
		return &models.Mechanic{}
	default:
		return &models.Showroom{}
	}
}

func singularName(prefix string) string {
	switch prefix {
	case "agents":
		return "Agent"
	case "consultants":
		return "Consultant"
	case "mechanics":
		return "Mechanic"
	default:
		return "Showroom"
	}
}

func validateMasterRelations(services store.Services, prefix string, instance interface{}) error {
	switch v := instance.(type) {
	case *models.Agent:
		return validateOrgBranch(services, v.OrganizationID, v.BranchID, true)
	case *models.Consultant:
		return validateOrgBranch(services, v.OrganizationID, v.BranchID, prefix != "consultants")
	case *models.Mechanic:
		return validateOrgBranch(services, v.OrganizationID, v.BranchID, true)
	case *models.Showroom:
		return validateOrgBranch(services, v.OrganizationID, v.BranchID, true)
	default:
		return nil
	}
}

func validateOrgBranch(services store.Services, orgID uint64, branchID *uint64, requireOrg bool) error {
	if requireOrg && orgID == 0 {
		return fmt.Errorf("Organization ID is required")
	}
	if orgID != 0 {
		var org models.Organization
		if err := services.Repos.DB.First(&org, orgID).Error; err != nil {
			return fmt.Errorf("Organization not found")
		}
	}
	if branchID != nil {
		var branch models.Branch
		if err := services.Repos.DB.First(&branch, *branchID).Error; err != nil {
			return fmt.Errorf("Branch not found")
		}
	}
	return nil
}

func pageResponse(content interface{}, page, size int, total int64) gin.H {
	totalPages := 0
	if size > 0 {
		totalPages = int((total + int64(size) - 1) / int64(size))
	}
	return gin.H{
		"content":          content,
		"pageable":         gin.H{"pageNumber": page, "pageSize": size},
		"totalElements":    total,
		"totalPages":       totalPages,
		"last":             page+1 >= totalPages,
		"size":             size,
		"number":           page,
		"sort":             gin.H{"sorted": false, "unsorted": true, "empty": true},
		"numberOfElements": len(content.([]gin.H)),
		"first":            page == 0,
		"empty":            len(content.([]gin.H)) == 0,
	}
}

func queryInt(c *gin.Context, key string, fallback int) int {
	raw := c.Query(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
