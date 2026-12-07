-- 0006_hierarchical_indicators.up.sql
-- Dukungan hierarki kategori legend (parent_id, icon_key, description) & indikator spasial custom (description, default_attributes_json).

ALTER TABLE map_layer_categories
    ADD COLUMN parent_id BIGINT UNSIGNED NULL;
ALTER TABLE map_layer_categories
    ADD COLUMN icon_key VARCHAR(60) NULL;
ALTER TABLE map_layer_categories
    ADD COLUMN description VARCHAR(255) NULL;
ALTER TABLE map_layer_categories
    ADD KEY idx_map_layer_cat_parent (parent_id, sort_order);
ALTER TABLE map_layer_categories
    ADD CONSTRAINT fk_map_layer_cat_parent FOREIGN KEY (parent_id) REFERENCES map_layer_categories (id) ON DELETE SET NULL;

ALTER TABLE map_layers
    ADD COLUMN description TEXT NULL;
ALTER TABLE map_layers
    ADD COLUMN default_attributes_json LONGTEXT NULL;
