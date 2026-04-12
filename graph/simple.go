package graph

// ============================================================
// INCISOS 1, 2 y 3 — Grafo simple: User, Movie, RATED
// ============================================================
//
// Schema:
//   (User {name: string, userId: string})
//   (Movie {title: string, movieId: integer, year: integer, plot: string})
//   (User)-[:RATED {rating: integer 0-5, timestamp: integer}]->(Movie)

import (
	"context"
	"fmt"
	"log"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

// ------------------------------------------------------------------
// INCISO 1 — Funciones parametrizadas para crear nodos y relaciones
// ------------------------------------------------------------------

// CreateUser creates a User node with the given parameters.
func CreateUser(ctx context.Context, driver neo4j.DriverWithContext, userId, name string) error {
	session := driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		query := `
			MERGE (u:User {userId: $userId})
			SET u.name = $name
		`
		params := map[string]any{
			"userId": userId,
			"name":   name,
		}
		_, err := tx.Run(ctx, query, params)
		return nil, err
	})
	if err != nil {
		return fmt.Errorf("CreateUser(%s): %w", userId, err)
	}
	log.Printf("  [+] User created  → userId=%s  name=%s", userId, name)
	return nil
}

// CreateMovie creates a Movie node with the given parameters.
func CreateMovie(ctx context.Context, driver neo4j.DriverWithContext, movieId int, title string, year int, plot string) error {
	session := driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		query := `
			MERGE (m:Movie {movieId: $movieId})
			SET m.title = $title,
			    m.year  = $year,
			    m.plot  = $plot
		`
		params := map[string]any{
			"movieId": movieId,
			"title":   title,
			"year":    year,
			"plot":    plot,
		}
		_, err := tx.Run(ctx, query, params)
		return nil, err
	})
	if err != nil {
		return fmt.Errorf("CreateMovie(%d): %w", movieId, err)
	}
	log.Printf("  [+] Movie created → movieId=%d  title=%s  year=%d", movieId, title, year)
	return nil
}

// CreateRating creates a RATED relationship between a User and a Movie.
func CreateRating(ctx context.Context, driver neo4j.DriverWithContext, userId string, movieId int, rating int, timestamp int) error {
	session := driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		query := `
			MATCH (u:User  {userId:  $userId})
			MATCH (m:Movie {movieId: $movieId})
			MERGE (u)-[r:RATED]->(m)
			SET r.rating    = $rating,
			    r.timestamp = $timestamp
		`
		params := map[string]any{
			"userId":    userId,
			"movieId":   movieId,
			"rating":    rating,
			"timestamp": timestamp,
		}
		_, err := tx.Run(ctx, query, params)
		return nil, err
	})
	if err != nil {
		return fmt.Errorf("CreateRating(user=%s, movie=%d): %w", userId, movieId, err)
	}
	log.Printf("  [+] RATED created → user=%s  movie=%d  rating=%d", userId, movieId, rating)
	return nil
}

// ------------------------------------------------------------------
// INCISO 3 — Funciones de búsqueda
// ------------------------------------------------------------------

// FindUser finds and prints a User by userId.
func FindUser(ctx context.Context, driver neo4j.DriverWithContext, userId string) error {
	session := driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		query := `
			MATCH (u:User {userId: $userId})
			RETURN u.userId AS userId, u.name AS name
		`
		res, err := tx.Run(ctx, query, map[string]any{"userId": userId})
		if err != nil {
			return nil, err
		}
		if res.Next(ctx) {
			record := res.Record()
			return record.AsMap(), nil
		}
		return nil, nil
	})

	if err != nil {
		return fmt.Errorf("FindUser: %w", err)
	}
	if result == nil {
		fmt.Printf("  [?] User not found: userId=%s\n", userId)
		return nil
	}

	data := result.(map[string]any)
	fmt.Printf("  [User] userId=%v  name=%v\n", data["userId"], data["name"])
	return nil
}

// FindMovie finds and prints a Movie by movieId.
func FindMovie(ctx context.Context, driver neo4j.DriverWithContext, movieId int) error {
	session := driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		query := `
			MATCH (m:Movie {movieId: $movieId})
			RETURN m.movieId AS movieId, m.title AS title, m.year AS year, m.plot AS plot
		`
		res, err := tx.Run(ctx, query, map[string]any{"movieId": movieId})
		if err != nil {
			return nil, err
		}
		if res.Next(ctx) {
			return res.Record().AsMap(), nil
		}
		return nil, nil
	})

	if err != nil {
		return fmt.Errorf("FindMovie: %w", err)
	}
	if result == nil {
		fmt.Printf("  [?] Movie not found: movieId=%d\n", movieId)
		return nil
	}

	data := result.(map[string]any)
	fmt.Printf("  [Movie] movieId=%v  title=%v  year=%v\n", data["movieId"], data["title"], data["year"])
	fmt.Printf("          plot=%v\n", data["plot"])
	return nil
}

// FindUserWithRatings finds a User and all movies they have rated.
func FindUserWithRatings(ctx context.Context, driver neo4j.DriverWithContext, userId string) error {
	session := driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	type Row struct {
		UserName  string
		Title     string
		Rating    int64
		Timestamp int64
	}

	results, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		query := `
			MATCH (u:User {userId: $userId})-[r:RATED]->(m:Movie)
			RETURN u.name AS userName, m.title AS title,
			       r.rating AS rating, r.timestamp AS timestamp
			ORDER BY r.rating DESC
		`
		res, err := tx.Run(ctx, query, map[string]any{"userId": userId})
		if err != nil {
			return nil, err
		}

		var rows []Row
		for res.Next(ctx) {
			rec := res.Record()
			rows = append(rows, Row{
				UserName:  rec.Values[0].(string),
				Title:     rec.Values[1].(string),
				Rating:    rec.Values[2].(int64),
				Timestamp: rec.Values[3].(int64),
			})
		}
		return rows, res.Err()
	})

	if err != nil {
		return fmt.Errorf("FindUserWithRatings: %w", err)
	}

	rows := results.([]Row)
	if len(rows) == 0 {
		fmt.Printf("  [?] No ratings found for userId=%s\n", userId)
		return nil
	}

	fmt.Printf("  [User] %s (userId=%s) has rated:\n", rows[0].UserName, userId)
	for _, r := range rows {
		fmt.Printf("         ★ %d/5  %-30s  (timestamp=%d)\n", r.Rating, r.Title, r.Timestamp)
	}
	return nil
}
