package repository

import (
	"context"
	"encoding/json"
)

type PopularBookData struct {
	BookID    int    `json:"bookId"`
	Title     string `json:"title"`
	LoanCount int    `json:"loanCount"`
}

type StatisticsData struct {
	TotalBooks      int
	TotalCopies     int
	AvailableCopies int
	TotalReaders    int
	ActiveLoans     int
	OverdueLoans    int
	TopBooks        []PopularBookData
	MonthlyLoans    [12]int
}

func (r *Repository) GetStatistics(ctx context.Context) (StatisticsData, error) {
	var stats StatisticsData
	var topJSON, monthlyJSON []byte

	query := `
	WITH popular AS (
		SELECT b.id, b.title, COUNT(l.id) AS loan_count
		FROM books b
		JOIN loans l ON l.book_id = b.id
		WHERE b.deleted_at IS NULL
		GROUP BY b.id, b.title
		ORDER BY loan_count DESC, b.id
		LIMIT 3
	),
	monthly AS (
		SELECT EXTRACT(MONTH FROM borrowed_at)::int AS month,
			COUNT(*) AS loan_count
		FROM loans
		GROUP BY 1
	)
	SELECT
		(SELECT COUNT(*) FROM books
		 WHERE deleted_at IS NULL),

		(SELECT COALESCE(SUM(total_copies), 0)
		 FROM books WHERE deleted_at IS NULL),

		(SELECT COALESCE(SUM(available_copies), 0)
		 FROM books WHERE deleted_at IS NULL),

		(SELECT COUNT(*) FROM readers
		 WHERE deleted_at IS NULL),

		(SELECT COUNT(*) FROM loans
		 WHERE is_returned = FALSE),

		(SELECT COUNT(*) FROM loans
		 WHERE is_returned = FALSE AND due_date < NOW()),

		(SELECT COALESCE(
			jsonb_agg(
				jsonb_build_object(
					'bookId', id,
					'title', title,
					'loanCount', loan_count
				)
				ORDER BY loan_count DESC, id
			), '[]'::jsonb
		) FROM popular),

		(SELECT jsonb_agg(
			COALESCE(m.loan_count, 0) ORDER BY g.month
		)
		FROM generate_series(1, 12) AS g(month)
		LEFT JOIN monthly m ON m.month = g.month)
	`

	err := r.q.QueryRowContext(ctx, query).Scan(
		&stats.TotalBooks,
		&stats.TotalCopies,
		&stats.AvailableCopies,
		&stats.TotalReaders,
		&stats.ActiveLoans,
		&stats.OverdueLoans,
		&topJSON,
		&monthlyJSON,
	)

	if err != nil {
		return stats, err
	}

	if err := json.Unmarshal(topJSON, &stats.TopBooks); err != nil {
		return stats, err
	}

	if err := json.Unmarshal(monthlyJSON, &stats.MonthlyLoans); err != nil {
		return stats, err
	}

	return stats, nil
}
