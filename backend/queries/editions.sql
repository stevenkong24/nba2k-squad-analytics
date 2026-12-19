-- name: ListGameEditions :many
SELECT code, name FROM game_editions ORDER BY code;
