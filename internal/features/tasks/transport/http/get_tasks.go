package tasks_transport_http

import (
	"fmt"
	"net/http"

	core_logger "github.com/VadimaChernov/golang-todoapp/internal/core/logger"
	core_http_request "github.com/VadimaChernov/golang-todoapp/internal/core/transport/http/request"
	core_http_response "github.com/VadimaChernov/golang-todoapp/internal/core/transport/http/response"
)

type GetTasksResponse []TaskDTOResponse

func (h *TasksHTTPHandler) GetTasks(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	authorUserID, limit, offset, err := getAuthorUserIDLimitOffsetQueryParams(r)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get authorUserID/limit/offset query params",
		)
		return
	}
	tasksDomains, err := h.tasksService.GetTasks(ctx, authorUserID, limit, offset)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get tasks",
		)
		return
	}
	response := GetTasksResponse(taskDTOsFromDomain(tasksDomains))
	responseHandler.JSONResponse(response, http.StatusOK)

}
func getAuthorUserIDLimitOffsetQueryParams(r *http.Request) (*int, *int, *int, error){
	const (
		authorUserIDQueryParamKey = "author_user_id"
		limitQueryParamKey        = "limit"
		offsetQueryParamKey       = "offset"
	)
	authorUserID, err := core_http_request.GetIntQueryParam(r, authorUserIDQueryParamKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get `author_user_id` query param: %w", err)
	}

	limit, err := core_http_request.GetIntQueryParam(r, limitQueryParamKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get `limit` query param: %w", err)

	}

	offset, err := core_http_request.GetIntQueryParam(r, offsetQueryParamKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get `offset` query param: %w", err)
	}
	return authorUserID, limit, offset, nil
}
