package store

import (
	"fmt"
	"time"
)

// Label represents a user-created tag for categorizing emails.
type Label struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	SortOrder int       `json:"sort_order"`
	Count     int       `json:"count,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// ContactGroup represents a group of email contacts.
type ContactGroup struct {
	ID        int              `json:"id"`
	Name      string           `json:"name"`
	Color     string           `json:"color"`
	Members   []ContactMember  `json:"members,omitempty"`
	CreatedAt time.Time        `json:"created_at"`
}

// ContactMember is a member of a contact group.
type ContactMember struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

// CreateLabel creates a new label.
func (db *DB) CreateLabel(name, color string) (*Label, error) {
	var maxOrder int
	db.conn.QueryRow("SELECT COALESCE(MAX(sort_order), 0) FROM labels").Scan(&maxOrder)

	res, err := db.conn.Exec(
		"INSERT INTO labels (name, color, sort_order) VALUES (?, ?, ?)",
		name, color, maxOrder+1)
	if err != nil {
		return nil, fmt.Errorf("creating label: %w", err)
	}

	id, _ := res.LastInsertId()
	return &Label{
		ID:        int(id),
		Name:      name,
		Color:     color,
		SortOrder: maxOrder + 1,
	}, nil
}

// ListLabels returns all labels with message counts.
func (db *DB) ListLabels() ([]Label, error) {
	rows, err := db.conn.Query(`
		SELECT l.id, l.name, l.color, l.sort_order, l.created_at,
			   COUNT(ml.message_id) as msg_count
		FROM labels l
		LEFT JOIN message_labels ml ON ml.label_id = l.id
		GROUP BY l.id
		ORDER BY l.sort_order, l.name`)
	if err != nil {
		return nil, fmt.Errorf("listing labels: %w", err)
	}
	defer rows.Close()

	var labels []Label
	for rows.Next() {
		var l Label
		if err := rows.Scan(&l.ID, &l.Name, &l.Color, &l.SortOrder, &l.CreatedAt, &l.Count); err != nil {
			return nil, fmt.Errorf("scanning label: %w", err)
		}
		labels = append(labels, l)
	}
	return labels, rows.Err()
}

// UpdateLabel updates a label's name and color.
func (db *DB) UpdateLabel(id int, name, color string) error {
	_, err := db.conn.Exec("UPDATE labels SET name = ?, color = ? WHERE id = ?", name, color, id)
	return err
}

// DeleteLabel removes a label and all associations.
func (db *DB) DeleteLabel(id int) error {
	_, err := db.conn.Exec("DELETE FROM labels WHERE id = ?", id)
	return err
}

// AddLabelToMessage associates a label with a message.
func (db *DB) AddLabelToMessage(messageID int64, labelID int) error {
	_, err := db.conn.Exec(
		"INSERT OR IGNORE INTO message_labels (message_id, label_id) VALUES (?, ?)",
		messageID, labelID)
	return err
}

// RemoveLabelFromMessage removes a label association.
func (db *DB) RemoveLabelFromMessage(messageID int64, labelID int) error {
	_, err := db.conn.Exec(
		"DELETE FROM message_labels WHERE message_id = ? AND label_id = ?",
		messageID, labelID)
	return err
}

// GetMessageLabels returns all labels for a message.
func (db *DB) GetMessageLabels(messageID int64) ([]Label, error) {
	rows, err := db.conn.Query(`
		SELECT l.id, l.name, l.color, l.sort_order, l.created_at
		FROM labels l
		JOIN message_labels ml ON ml.label_id = l.id
		WHERE ml.message_id = ?
		ORDER BY l.sort_order`, messageID)
	if err != nil {
		return nil, fmt.Errorf("getting message labels: %w", err)
	}
	defer rows.Close()

	var labels []Label
	for rows.Next() {
		var l Label
		if err := rows.Scan(&l.ID, &l.Name, &l.Color, &l.SortOrder, &l.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning label: %w", err)
		}
		labels = append(labels, l)
	}
	return labels, rows.Err()
}

// CreateContactGroup creates a new contact group.
func (db *DB) CreateContactGroup(name, color string) (*ContactGroup, error) {
	res, err := db.conn.Exec(
		"INSERT INTO contact_groups (name, color) VALUES (?, ?)", name, color)
	if err != nil {
		return nil, fmt.Errorf("creating contact group: %w", err)
	}
	id, _ := res.LastInsertId()
	return &ContactGroup{ID: int(id), Name: name, Color: color}, nil
}

// ListContactGroups returns all contact groups with members.
func (db *DB) ListContactGroups() ([]ContactGroup, error) {
	rows, err := db.conn.Query(
		"SELECT id, name, color, created_at FROM contact_groups ORDER BY name")
	if err != nil {
		return nil, fmt.Errorf("listing contact groups: %w", err)
	}
	defer rows.Close()

	var groups []ContactGroup
	for rows.Next() {
		var g ContactGroup
		if err := rows.Scan(&g.ID, &g.Name, &g.Color, &g.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning group: %w", err)
		}

		// Load members
		memberRows, err := db.conn.Query(
			"SELECT email, name FROM contact_group_members WHERE group_id = ? ORDER BY name, email", g.ID)
		if err != nil {
			return nil, fmt.Errorf("loading group members: %w", err)
		}
		for memberRows.Next() {
			var m ContactMember
			if err := memberRows.Scan(&m.Email, &m.Name); err != nil {
				memberRows.Close()
				return nil, fmt.Errorf("scanning member: %w", err)
			}
			g.Members = append(g.Members, m)
		}
		memberRows.Close()

		groups = append(groups, g)
	}
	return groups, rows.Err()
}

// UpdateContactGroup updates a contact group.
func (db *DB) UpdateContactGroup(id int, name, color string) error {
	_, err := db.conn.Exec("UPDATE contact_groups SET name = ?, color = ? WHERE id = ?", name, color, id)
	return err
}

// DeleteContactGroup removes a contact group and its members.
func (db *DB) DeleteContactGroup(id int) error {
	_, err := db.conn.Exec("DELETE FROM contact_groups WHERE id = ?", id)
	return err
}

// AddGroupMember adds a member to a contact group.
func (db *DB) AddGroupMember(groupID int, email, name string) error {
	_, err := db.conn.Exec(
		"INSERT OR REPLACE INTO contact_group_members (group_id, email, name) VALUES (?, ?, ?)",
		groupID, email, name)
	return err
}

// RemoveGroupMember removes a member from a contact group.
func (db *DB) RemoveGroupMember(groupID int, email string) error {
	_, err := db.conn.Exec(
		"DELETE FROM contact_group_members WHERE group_id = ? AND email = ?",
		groupID, email)
	return err
}
