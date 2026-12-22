package http

import (
	"net/http"
	"strconv"

	"gia-starter-app-V1/internal/modules/users/dto"
	"gia-starter-app-V1/internal/modules/users/services"
	sharedAuth "gia-starter-app-V1/internal/shared/auth"
	appErr "gia-starter-app-V1/internal/shared/errors"
	"gia-starter-app-V1/internal/shared/httpx"
	"gia-starter-app-V1/internal/shared/response"

	"github.com/gin-gonic/gin"
)

type UsersHandler struct {
	usersService services.UsersService
}

func NewUsersHandler(usersService services.UsersService) *UsersHandler {
	return &UsersHandler{usersService: usersService}
}

// Index godoc
// @Summary      List users
// @Description  Returns all non-deleted users, including inactive accounts (admin only)
// @Tags         Users
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  response.Response{data=[]dto.UserResponse}
// @Failure      401  {object}  response.Response{error=map[string]string}
// @Failure      403  {object}  response.Response{error=map[string]string}
// @Failure      500  {object}  response.Response{error=map[string]string}
// @Router       /users [get]
func (h *UsersHandler) Index(c *gin.Context) {
	users, err := h.usersService.ListUsers(c.Request.Context())
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.ApiSuccessResponse(http.StatusOK, "Users retrieved successfully", users))
}

// GetUserHandler godoc
// @Summary      Get user by ID
// @Description  Returns a single non-deleted user by ID (admin only)
// @Tags         Users
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  response.Response{data=dto.UserResponse}
// @Failure      400  {object}  response.Response{error=map[string]string}
// @Failure      401  {object}  response.Response{error=map[string]string}
// @Failure      403  {object}  response.Response{error=map[string]string}
// @Failure      404  {object}  response.Response{error=map[string]string}
// @Router       /users/{id} [get]
func (h *UsersHandler) GetUserHandler(c *gin.Context) {
	id, ok := parseUserID(c)
	if !ok {
		return
	}
	user, err := h.usersService.GetUser(c.Request.Context(), id)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.ApiSuccessResponse(http.StatusOK, "User retrieved successfully", user))
}

// CreateUserHandler godoc
// @Summary      Create a new user
// @Description  Creates a new user account. Email must be unique and the password will be hashed using bcrypt before storage.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CreateUser  true  "Create user request payload"
// @Success      201      {object}  response.Response                            "User created successfully"
// @Failure      400      {object}  response.Response{error=map[string]string}  "Validation error"
// @Failure      409      {object}  response.Response{error=map[string]string}  "Email or username already registered"
// @Failure      500      {object}  response.Response{error=map[string]string}  "Internal server error"
// @Router       /users [post]
func (h *UsersHandler) CreateUserHandler(c *gin.Context) {
	var reqUser dto.CreateUser

	if err := c.ShouldBindJSON(&reqUser); err != nil {
		httpx.WriteError(c, appErr.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "invalid user request"))
		return
	}

	if err := h.usersService.CreateUser(c.Request.Context(), reqUser); err != nil {
		httpx.WriteError(c, err)
		return
	}

	res := response.ApiSuccessResponse(http.StatusCreated, "User created successfully", nil)
	c.JSON(http.StatusCreated, res)
}

// UpdateUserHandler godoc
// @Summary      Update user
// @Description  Partially updates a user's fields (admin only). Omitted fields remain unchanged.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      int              true  "User ID"
// @Param        request  body      dto.UpdateUser   true  "Update user payload"
// @Success      200      {object}  response.Response{data=dto.UserResponse}
// @Failure      400      {object}  response.Response{error=map[string]string}
// @Failure      401      {object}  response.Response{error=map[string]string}
// @Failure      403      {object}  response.Response{error=map[string]string}
// @Failure      404      {object}  response.Response{error=map[string]string}
// @Failure      409      {object}  response.Response{error=map[string]string}
// @Router       /users/{id} [put]
func (h *UsersHandler) UpdateUserHandler(c *gin.Context) {
	id, ok := parseUserID(c)
	if !ok {
		return
	}
	actingUserID, ok := actingUserID(c)
	if !ok {
		return
	}

	var req dto.UpdateUser
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, appErr.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "invalid user request"))
		return
	}

	user, err := h.usersService.UpdateUser(c.Request.Context(), actingUserID, id, req)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.ApiSuccessResponse(http.StatusOK, "User updated successfully", user))
}

// DeleteUserHandler godoc
// @Summary      Delete user
// @Description  Soft-deletes a user by ID (admin only)
// @Tags         Users
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  response.Response
// @Failure      400  {object}  response.Response{error=map[string]string}
// @Failure      401  {object}  response.Response{error=map[string]string}
// @Failure      403  {object}  response.Response{error=map[string]string}
// @Failure      404  {object}  response.Response{error=map[string]string}
// @Router       /users/{id} [delete]
func (h *UsersHandler) DeleteUserHandler(c *gin.Context) {
	id, ok := parseUserID(c)
	if !ok {
		return
	}
	actingUserID, ok := actingUserID(c)
	if !ok {
		return
	}

	if err := h.usersService.DeleteUser(c.Request.Context(), actingUserID, id); err != nil {
		httpx.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.ApiSuccessResponse(http.StatusOK, "User deleted successfully", nil))
}

func parseUserID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		httpx.WriteError(c, appErr.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "invalid user id"))
		return 0, false
	}
	return uint(id), true
}

func actingUserID(c *gin.Context) (uint, bool) {
	value, exists := c.Get(sharedAuth.UserIDContextKey)
	id, ok := value.(uint)
	if !exists || !ok || id == 0 {
		httpx.WriteError(c, appErr.ErrUnauthorized)
		return 0, false
	}
	return id, true
}
