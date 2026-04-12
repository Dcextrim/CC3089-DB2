package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"lab08/db"
	"lab08/graph"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

func main() {
	uri := os.Getenv("NEO4J_URI")
	username := os.Getenv("NEO4J_USERNAME")
	password := os.Getenv("NEO4J_PASSWORD")

	if uri == "" || username == "" || password == "" {
		log.Fatal("Define NEO4J_URI, NEO4J_USERNAME y NEO4J_PASSWORD como variables de entorno.")
	}

	driver, err := db.Connect(uri, username, password)
	if err != nil {
		log.Fatalf("%v", err)
	}
	defer driver.Close(context.Background())

	ctx := context.Background()

	// INCISOS 1 & 2
	fmt.Println("\n══════════════════════════════════════════════════")
	fmt.Println("  INCISOS 1 & 2 — Grafo simple (User / Movie / RATED)")
	fmt.Println("══════════════════════════════════════════════════")
	if err := seedSimpleGraph(ctx, driver); err != nil {
		log.Fatalf("seedSimpleGraph: %v", err)
	}

	// INCISO 3
	fmt.Println("\n══════════════════════════════════════════════════")
	fmt.Println("  INCISO 3 — Búsqueda de nodos y relaciones")
	fmt.Println("══════════════════════════════════════════════════")

	fmt.Println("\n→ FindUser(userId='U001'):")
	if err := graph.FindUser(ctx, driver, "U001"); err != nil {
		log.Printf("FindUser: %v", err)
	}

	fmt.Println("\n→ FindMovie(movieId=1):")
	if err := graph.FindMovie(ctx, driver, 1); err != nil {
		log.Printf("FindMovie: %v", err)
	}

	fmt.Println("\n→ FindUserWithRatings(userId='U003'):")
	if err := graph.FindUserWithRatings(ctx, driver, "U003"); err != nil {
		log.Printf("FindUserWithRatings: %v", err)
	}

	// INCISO 4
	fmt.Println("\n══════════════════════════════════════════════════")
	fmt.Println("  INCISO 4 — Grafo extendido (Person / Movie / Genre / User)")
	fmt.Println("══════════════════════════════════════════════════")
	if err := seedExtendedGraph(ctx, driver); err != nil {
		log.Fatalf("seedExtendedGraph: %v", err)
	}

	fmt.Println("\nLaboratorio 07 finalizado.")
}

// ---------------------------------------------------------------
// INCISO 2 — Población del grafo simple
// ---------------------------------------------------------------

func seedSimpleGraph(ctx context.Context, driver neo4j.DriverWithContext) error {
	fmt.Println("\n  [Usuarios]")
	users := []struct{ id, name string }{
		{"U001", "Alice Mendoza"},
		{"U002", "Carlos López"},
		{"U003", "María García"},
		{"U004", "Diego Ramírez"},
		{"U005", "Sofia Herrera"},
	}
	for _, u := range users {
		if err := graph.CreateUser(ctx, driver, u.id, u.name); err != nil {
			return err
		}
	}

	fmt.Println("\n  [Películas]")
	type movie struct {
		id    int
		title string
		year  int
		plot  string
	}
	movies := []movie{
		{1, "The Matrix", 1999, "A hacker discovers the world is a simulation."},
		{2, "Inception", 2010, "A thief enters dreams to plant an idea."},
		{3, "Interstellar", 2014, "Astronauts seek a new home for humanity."},
		{4, "The Dark Knight", 2008, "Batman faces the Joker in Gotham City."},
		{5, "Pulp Fiction", 1994, "Interconnected crime stories in Los Angeles."},
		{6, "Parasite", 2019, "A poor family infiltrates a wealthy household."},
	}
	for _, m := range movies {
		if err := graph.CreateMovie(ctx, driver, m.id, m.title, m.year, m.plot); err != nil {
			return err
		}
	}

	fmt.Println("\n  [Ratings]")
	type rating struct {
		userId  string
		movieId int
		rating  int
		ts      int
	}
	ratings := []rating{
		// Alice — 3 películas
		{"U001", 1, 5, 1710000000},
		{"U001", 2, 4, 1710001000},
		{"U001", 3, 5, 1710002000},
		// Carlos — 2 películas
		{"U002", 1, 3, 1710003000},
		{"U002", 4, 5, 1710004000},
		// María — 2 películas
		{"U003", 2, 4, 1710005000},
		{"U003", 5, 5, 1710006000},
		// Diego — 2 películas
		{"U004", 3, 2, 1710007000},
		{"U004", 6, 5, 1710008000},
		// Sofia — 3 películas
		{"U005", 4, 4, 1710009000},
		{"U005", 5, 3, 1710010000},
		{"U005", 6, 5, 1710011000},
	}
	for _, r := range ratings {
		if err := graph.CreateRating(ctx, driver, r.userId, r.movieId, r.rating, r.ts); err != nil {
			return err
		}
	}
	return nil
}

// ---------------------------------------------------------------
// INCISO 4 — Población del grafo extendido
// ---------------------------------------------------------------

func seedExtendedGraph(ctx context.Context, driver neo4j.DriverWithContext) error {

	// Géneros
	fmt.Println("\n  [Géneros]")
	for _, g := range []string{"Action", "Sci-Fi", "Drama", "Crime", "Thriller"} {
		if err := graph.CreateGenre(ctx, driver, g); err != nil {
			return err
		}
	}

	// Actores
	fmt.Println("\n  [Actores]")
	actors := []graph.PersonParams{
		{
			Name: "Keanu Reeves", TmdbId: 6384,
			Born: "1964-09-02T00:00:00Z", BornIn: "Beirut",
			URL: "https://www.themoviedb.org/person/6384", ImdbId: 206,
			Bio:    "Canadian actor known for action roles.",
			Poster: "https://image.tmdb.org/t/p/w500/4D0PpNI0kmP58hgrwGC3wCjxhnm.jpg",
		},
		{
			Name: "Carrie-Anne Moss", TmdbId: 401,
			Born: "1967-08-21T00:00:00Z", BornIn: "Burnaby",
			URL: "https://www.themoviedb.org/person/401", ImdbId: 578,
			Bio:    "Canadian actress famous for Trinity in The Matrix.",
			Poster: "https://image.tmdb.org/t/p/w500/8iATAc5z5XOuk4Xx4FkBlXOa9Vy.jpg",
		},
		{
			Name: "Leonardo DiCaprio", TmdbId: 6193,
			Born: "1974-11-11T00:00:00Z", BornIn: "Los Angeles",
			URL: "https://www.themoviedb.org/person/6193", ImdbId: 138,
			Bio:    "American actor and film producer.",
			Poster: "https://image.tmdb.org/t/p/w500/wo2hJpn04vbtmh0B9utCFdsQhxM.jpg",
		},
	}
	for _, a := range actors {
		if err := graph.CreateActor(ctx, driver, a); err != nil {
			return err
		}
	}

	// Directores
	fmt.Println("\n  [Directores]")
	directors := []graph.PersonParams{
		{
			Name: "Christopher Nolan", TmdbId: 525,
			Born: "1970-07-30T00:00:00Z", BornIn: "London",
			URL: "https://www.themoviedb.org/person/525", ImdbId: 634,
			Bio:    "British-American filmmaker known for mind-bending narratives.",
			Poster: "https://image.tmdb.org/t/p/w500/xuAIuYSmsUzKlUMBFGVZaWsY3DZ.jpg",
		},
	}
	for _, d := range directors {
		if err := graph.CreateDirector(ctx, driver, d); err != nil {
			return err
		}
	}

	// Actor+Director
	fmt.Println("\n  [Actor+Director]")
	adPeople := []graph.PersonParams{
		{
			Name: "Lana Wachowski", TmdbId: 9340,
			Born: "1965-06-21T00:00:00Z", BornIn: "Chicago",
			URL: "https://www.themoviedb.org/person/9340", ImdbId: 905,
			Bio:    "American filmmaker, co-creator of The Matrix franchise.",
			Poster: "https://image.tmdb.org/t/p/w500/ioXpnNZa0M3j7MnDBkIrGLJZRPR.jpg",
		},
	}
	for _, ad := range adPeople {
		if err := graph.CreateActorDirector(ctx, driver, ad); err != nil {
			return err
		}
	}

	// Películas extendidas
	fmt.Println("\n  [Películas extendidas]")
	extMovies := []graph.MovieParams{
		{
			Title: "The Matrix", TmdbId: 603,
			Released: "1999-03-31T00:00:00Z", ImdbRating: 8.7,
			MovieId: 1, Year: 1999, ImdbId: 133093, Runtime: 136,
			Countries: []string{"USA", "Australia"}, ImdbVotes: 1800000,
			Revenue: 463517383, Plot: "A hacker discovers reality is a simulation.",
			Poster:    "https://image.tmdb.org/t/p/w500/f89U3ADr1oiB1s9GkdPOEpXUk5H.jpg",
			Budget:    63000000,
			Languages: []string{"English"},
			URL:       "https://www.themoviedb.org/movie/603",
		},
		{
			Title: "Inception", TmdbId: 27205,
			Released: "2010-07-16T00:00:00Z", ImdbRating: 8.8,
			MovieId: 2, Year: 2010, ImdbId: 1375666, Runtime: 148,
			Countries: []string{"USA", "UK"}, ImdbVotes: 2300000,
			Revenue: 836848102, Plot: "A thief enters dreams to plant an idea.",
			Poster:    "https://image.tmdb.org/t/p/w500/9gk7adHYeDvHkCSEqAvQNLV5Uge.jpg",
			Budget:    160000000,
			Languages: []string{"English", "Japanese", "French"},
			URL:       "https://www.themoviedb.org/movie/27205",
		},
	}
	for _, m := range extMovies {
		if err := graph.CreateExtendedMovie(ctx, driver, m); err != nil {
			return err
		}
	}

	// Usuarios extendidos
	fmt.Println("\n  [Usuarios extendidos]")
	extUsers := []struct {
		id   int
		name string
	}{
		{1, "Alice Mendoza"},
		{2, "Carlos López"},
		{3, "María García"},
	}
	for _, u := range extUsers {
		if err := graph.CreateExtendedUser(ctx, driver, u.id, u.name); err != nil {
			return err
		}
	}

	// ACTED_IN
	fmt.Println("\n  [ACTED_IN]")
	actsIn := []struct {
		actorId, movieId int
		role             string
	}{
		{6384, 1, "Neo"},
		{401, 1, "Trinity"},
		{6193, 2, "Dom Cobb"},
	}
	for _, r := range actsIn {
		if err := graph.CreateActedIn(ctx, driver, r.actorId, r.movieId, r.role); err != nil {
			return err
		}
	}

	// DIRECTED
	fmt.Println("\n  [DIRECTED]")
	directs := []struct {
		dirId, movieId int
		role           string
	}{
		{9340, 1, "Director"},
		{525, 2, "Director"},
	}
	for _, r := range directs {
		if err := graph.CreateDirected(ctx, driver, r.dirId, r.movieId, r.role); err != nil {
			return err
		}
	}

	// IN_GENRE
	fmt.Println("\n  [IN_GENRE]")
	inGenre := []struct {
		movieId   int
		genreName string
	}{
		{1, "Action"},
		{1, "Sci-Fi"},
		{2, "Action"},
		{2, "Thriller"},
		{2, "Sci-Fi"},
	}
	for _, g := range inGenre {
		if err := graph.CreateInGenre(ctx, driver, g.movieId, g.genreName); err != nil {
			return err
		}
	}

	// RATED extendido
	fmt.Println("\n  [RATED extendido]")
	extRatings := []struct{ userId, movieId, rating, ts int }{
		{1, 1, 5, 1710000000},
		{1, 2, 4, 1710001000},
		{2, 1, 3, 1710002000},
		{2, 2, 5, 1710003000},
		{3, 1, 4, 1710004000},
		{3, 2, 5, 1710005000},
	}
	for _, r := range extRatings {
		if err := graph.CreateExtendedRating(ctx, driver, r.userId, r.movieId, r.rating, r.ts); err != nil {
			return err
		}
	}

	return nil
}
