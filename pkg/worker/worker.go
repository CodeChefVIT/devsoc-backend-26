package worker

import (
	
	"context"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"

)


func SignupWorker(ctx context.Context, jobs <-chan dto.SignupJob, results chan<- dto.SignupResult) {
	for job := range jobs {
		password, err := SignupUser(ctx, job.Email)
		if err != nil {
			results <- dto.SignupResult{
				Email:  job.Email,
				Status: "FAILED",
				Error:  err.Error(),
			}
			continue
		}

		results <- dto.SignupResult{
			Email:    job.Email,
			Password: password,
			Status:   "SUCCESS",
		}
	}
}


