package services

import "context"

func (s *PostgresService) GetStatistics(ctx context.Context) (Statistics, error) {
	data, err := s.repo.GetStatistics(ctx)

	if err != nil {
		return Statistics{}, err
	}

	stats := Statistics{
		TotalBooks:      data.TotalBooks,
		TotalCopies:     data.TotalCopies,
		AvailableCopies: data.AvailableCopies,
		TotalReaders:    data.TotalReaders,
		ActiveLoans:     data.ActiveLoans,
		OverdueLoans:    data.OverdueLoans,
		MonthlyLoans:    data.MonthlyLoans,
		TopBooks:        make([]PopularBook, 0),
	}

	for _, book := range data.TopBooks {
		stats.TopBooks = append(stats.TopBooks, PopularBook{
			BookID:    book.BookID,
			Title:     book.Title,
			LoanCount: book.LoanCount,
		})
	}

	stats.AvailabilityPercentage = CalculateAvailability(
		stats.AvailableCopies,
		stats.TotalCopies,
	)

	return stats, nil
}
