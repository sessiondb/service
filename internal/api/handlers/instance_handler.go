// Copyright (c) 2026 Sai Mouli Bandari. Licensed under Business Source License 1.1.

package handlers

import (
	"fmt"
	"net/http"
	"sessiondb/internal/models"
	"sessiondb/internal/repository"
	"sessiondb/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type InstanceHandler struct {
	Service     *service.InstanceService
	SyncService *service.SyncService
}

func NewInstanceHandler(service *service.InstanceService, syncService *service.SyncService) *InstanceHandler {
	return &InstanceHandler{Service: service, SyncService: syncService}
}

type CreateInstanceRequest struct {
	Name              string `json:"name" binding:"required"`
	Host              string `json:"host" binding:"required"`
	Port              int    `json:"port" binding:"required"`
	Type              string `json:"type" binding:"required"`
	Username          string `json:"username" binding:"required"`
	Password          string `json:"password" binding:"required"`
	SSLMode           string `json:"sslMode"` // Postgres: disable, require, verify-ca, verify-full. Empty = disable.
	IsProd            bool   `json:"isProd"`
	MonitoringEnabled bool   `json:"monitoringEnabled"`
	AlertEmail        string `json:"alertEmail"`
}

func (h *InstanceHandler) ListInstances(c *gin.Context) {
	instances, err := h.Service.GetAllInstances()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Filter for regular users (remove credentials)
	type UserView struct {
		ID                uuid.UUID `json:"id"`
		Name              string    `json:"name"`
		Host              string    `json:"host"`
		Port              int       `json:"port"`
		Type              string    `json:"type"`
		Status            string    `json:"status"`
		IsProd            bool      `json:"isProd"`
		MonitoringEnabled bool      `json:"monitoringEnabled"`
	}

	result := make([]UserView, len(instances))
	for i, inst := range instances {
		result[i] = UserView{
			ID:                inst.ID,
			Name:              inst.Name,
			Host:              inst.Host,
			Port:              inst.Port,
			Type:              inst.Type,
			Status:            inst.Status,
			IsProd:            inst.IsProd,
			MonitoringEnabled: inst.MonitoringEnabled,
		}
	}

	c.JSON(http.StatusOK, result)
}

func (h *InstanceHandler) AdminListInstances(c *gin.Context) {
	instances, err := h.Service.GetAllInstances()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Admin view includes username, lastSync, sslMode
	c.JSON(http.StatusOK, instances)
}

func (h *InstanceHandler) CreateInstance(c *gin.Context) {
	var req CreateInstanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	instance, err := h.Service.CreateInstance(req.Name, req.Host, req.Port, req.Type, req.Username, req.Password, req.SSLMode, req.IsProd, req.MonitoringEnabled, req.AlertEmail)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Trigger initial sync automatically (all databases)
	go h.SyncService.SyncInstance(instance.ID, "")

	c.JSON(http.StatusCreated, gin.H{"success": true, "data": instance})
}

func (h *InstanceHandler) UpdateInstance(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	instance, err := h.Service.UpdateInstance(id, updates)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": instance})
}

func (h *InstanceHandler) SyncInstance(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	type SyncRequest struct {
		DatabaseName string `json:"databaseName"`
	}
	var req SyncRequest
	_ = c.ShouldBindJSON(&req) // Ignore error, field is optional

	// Trigger background sync
	go h.SyncService.SyncInstance(id, req.DatabaseName)

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Sync started"})
}

func (h *InstanceHandler) GetMonitoringLogs(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	limitStr := c.DefaultQuery("limit", "10")
	var limit int
	fmt.Sscanf(limitStr, "%d", &limit)

	// We need monitoring repo here, or add to InstanceService.
	// For simplicity, I'll add it to InstanceService or just use repository.DB directly if I don't want to refactor again.
	// Better to use repository.
	var logs []models.DBMonitoringLog
	if err := repository.DB.Where("instance_id = ?", id).Order("created_at desc").Limit(limit).Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, logs)
}
