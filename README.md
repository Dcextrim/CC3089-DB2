# Lab 07 — Building Neo4j Applications (Go + Docker)

## Estructura del proyecto

```
lab08/
├── Dockerfile
├── docker-compose.yml
├── .env.example          ← copia a .env y pon tus credenciales
├── go.mod
├── main.go               ← orquesta todos los incisos
├── db/
│   └── connection.go     ← conexión a AuraDB
└── graph/
    ├── simple.go         ← Incisos 1, 2, 3 (User / Movie / RATED)
    └── extended.go       ← Inciso 4 (Person / Movie / Genre / User)
```

## Qué hace cada inciso

| Inciso | Ubicación | Descripción |
|--------|-----------|-------------|
| 1 | `graph/simple.go` | `CreateUser`, `CreateMovie`, `CreateRating` (parametrizadas) |
| 2 | `main.go → seedSimpleGraph` | 5 usuarios, 6 películas, ratings (cada usuario ≥ 2 películas) |
| 3 | `graph/simple.go` | `FindUser`, `FindMovie`, `FindUserWithRatings` |
| 4 | `graph/extended.go` + `main.go → seedExtendedGraph` | Grafo completo con Person:Actor, Person:Director, Genre |

## Pasos para correr

### 1. Ejecuta con Docker Compose
```bash
docker compose up --build
```

En la consola se vera la creación de todos los nodos/relaciones y los resultados de las búsquedas.

### (Alternativa) Sin Docker
```bash
go mod tidy
export NEO4J_URI="neo4j+s://xxxx.databases.neo4j.io"
export NEO4J_USERNAME="neo4j"
export NEO4J_PASSWORD="tu-password"
go run .
```

## Queries de verificación en Neo4j Browser

Queries para probar en Neo4J AuraDB para verificar:

```cypher
// Ver todos los usuarios y sus ratings (inciso 2)
MATCH (u:User)-[r:RATED]->(m:Movie)
RETURN u.name, m.title, r.rating
ORDER BY u.name, r.rating DESC

// Ver actores y sus películas (inciso 4)
MATCH (a:Actor)-[r:ACTED_IN]->(m:Movie)
RETURN a.name, r.role, m.title

// Ver grafo completo de géneros
MATCH (m:Movie)-[:IN_GENRE]->(g:Genre)
RETURN m.title, collect(g.name) AS genres
```
