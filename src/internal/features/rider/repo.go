package rider

import (
	"context"
	"database/sql"
	"fmt"
)

type repo struct {
	db *sql.DB
}

func newRepo(db *sql.DB) *repo {
	return &repo{db: db}
}

func (r *repo) GetAllRiders(ctx context.Context) ([]Rider, error) {
	stmt := `SELECT r.id, r.first_name, r.last_name, r.nickname, r.nationality, r.birth_date, r.discipline,
				r.team_id, t.name as team
				FROM riders r
				LEFT JOIN teams t ON r.team_id = t.id
	`
	if r.db == nil {
		return nil, fmt.Errorf("repo.db is nil")
	}
	rows, err := r.db.QueryContext(ctx, stmt)
	if err != nil {
		return nil, fmt.Errorf("query all riders failed: %w", err)
	}
	defer rows.Close()

	data := make([]Rider, 0)

	var stringBirthday *string

	for rows.Next() {
		var rider Rider
		if err := rows.Scan(
			&rider.ID,
			&rider.FirstName,
			&rider.LastName,
			&rider.NickName,
			&rider.Nationality,
			&stringBirthday,
			&rider.Discipline,
			&rider.TeamID,
			&rider.Team,
		); err != nil {
			return nil, fmt.Errorf("query all riders failed: %w", err)
		}
		data = append(data, rider)
	}
	return data, nil

}

func (r *repo) GetRiderDetails(ctx context.Context, id int) (*RiderDetails, error) {

	stmt := `SELECT r.id, 
					r.first_name, r.last_name, r.nickname, r.nationality, r.birth_date, r.discipline,
				r.team_id, t.name as team
				FROM riders r
				LEFT JOIN teams t ON r.team_id = t.id
				WHERE r.id = $1
				`
	// query the competition history of the given rider
	stmt2 := `SELECT competitions.id, competitions.name,
					 competition_instances.location,
					 competition_instances.country,
					 competition_instances.start_date,
					 competition_instances.status,
					 rider_competition_instances.position
	FROM rider_competition_instances
				JOIN competition_instances ON 
					rider_competition_instances.competition_instance_id = competition_instances.id
				JOIN competitions ON
					competition_instances.competition_id = competitions.id
				WHERE rider_id = $1
	`

	stmt3 := `SELECT bikes.id, bikes.brand, bikes.model, 
					bikes.model_year,
					bikes.category, bikes.wheel_size,
					bikes.travel_front_mm,
					bikes.travel_rear_mm,
					bikes.weight_kg
			FROM rider_bikes
			JOIN bikes ON rider_bikes.bike_id = bikes.id
			WHERE rider_id = $1
			AND rider_bikes.active = 1
	`

	var result RiderDetails
	var rider Rider
	comp := make([]RiderCompetition, 0)
	bikes := make([]RiderBike, 0)
	var stringBirthDay *string

	if err := r.db.QueryRowContext(ctx, stmt, id).Scan(&rider.ID,
		&rider.FirstName,
		&rider.LastName,
		&rider.NickName,
		&rider.Nationality,
		&stringBirthDay,
		&rider.Discipline,
		&rider.TeamID,
		&rider.Team); err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, stmt2, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// hier fragen wir
	for rows.Next() {
		var c RiderCompetition
		if err := rows.Scan(&c.ID,
			&c.Name,
			&c.Location,
			&c.Country,
			&c.Date,
			&c.State,
			&c.Position); err != nil {
			return nil, err
		}
		comp = append(comp, c)
	}

	brows, err := r.db.QueryContext(ctx, stmt3, id)
	if err != nil {
		return nil, err
	}
	defer brows.Close()

	for brows.Next() {
		var b RiderBike
		if err := brows.Scan(&b.ID, &b.Brand, &b.Model, &b.ModelYear,
			&b.Category,
			&b.WheelSize,
			&b.TravelFrontMM, &b.TravelRearMM, &b.WeightKg,
		); err != nil {
			return nil, err
		}
		bikes = append(bikes, b)

	}

	fmt.Printf("len(bikes): %d\n", len(bikes))
	result.Rider = rider
	result.Competitions = comp
	result.Bikes = bikes
	return &result, nil
}

func (r *repo) GetBikes(ctx context.Context, id int) ([]RiderBike, error) {

	bikes := make([]RiderBike, 0)
	stmt := `SELECT bikes.id, bikes.brand, bikes.model, 
					bikes.model_year,
					bikes.category, bikes.wheel_size,
					bikes.travel_front_mm,
					bikes.travel_rear_mm,
					bikes.weight_kg
			FROM rider_bikes
			JOIN bikes ON rider_bikes.bike_id = bikes.id
			WHERE rider_id = $1
			AND rider_bikes.active = 1
	`

	rows, err := r.db.QueryContext(ctx, stmt, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var b RiderBike
		if err := rows.Scan(&b.ID, &b.Brand, &b.Model, &b.ModelYear,
			&b.Category,
			&b.WheelSize,
			&b.TravelFrontMM, &b.TravelRearMM, &b.WeightKg,
		); err != nil {
			return nil, err
		}
		bikes = append(bikes, b)

	}

	return bikes, nil

}
