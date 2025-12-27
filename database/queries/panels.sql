-- name: UpsertPanel :exec
INSERT INTO panels(panel_no, panel_json)
VALUES ($1, $2)
ON CONFLICT (panel_no)
DO UPDATE SET panel_json = EXCLUDED.panel_json, updated_at = now();

-- name: GetAllPanels :many
SELECT panel_no, panel_json FROM panels ORDER BY panel_no;

-- name: DeletePanel :execrows
DELETE FROM panels WHERE panel_no = $1;

-- name: GetPanelByNo :one
SELECT panel_json FROM panels WHERE panel_no=$1;

-- name: UpdatePanelJSON :exec
UPDATE panels SET panel_json=$2, updated_at=now() WHERE panel_no=$1;
