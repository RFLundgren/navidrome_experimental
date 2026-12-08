package persistence

import . "github.com/Masterminds/squirrel"

// FolderTreeFilter matches the songs in a folder and in all of its subfolders.
func FolderTreeFilter(folderID string) Sqlizer {
	return Expr(`media_file.folder_id IN (
		WITH RECURSIVE tree(id) AS (
			SELECT ?
			UNION
			SELECT folder.id FROM folder JOIN tree ON folder.parent_id = tree.id
		)
		SELECT id FROM tree
	)`, folderID)
}
