package rider

import "context"

type service struct {
	repo *repo
}

func newService(repo *repo) *service {
	return &service{repo: repo}
}

func (s *service) GetAllRiders(ctx context.Context) ([]Rider, error) {
	return s.repo.GetAllRiders(ctx)
}

func (s *service) GetRiderDetails(ctx context.Context, id int) (*RiderDetails, error) {
	return s.repo.GetRiderDetails(ctx, id)
}

func (s *service) GetBikes(ctx context.Context, id int) ([]RiderBike, error) {
	return s.repo.GetBikes(ctx, id)

}
