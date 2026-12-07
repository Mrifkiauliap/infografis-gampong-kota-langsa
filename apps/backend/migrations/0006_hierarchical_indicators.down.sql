-- 0006_hierarchical_indicators.down.sql
ALTER TABLE map_layers
    DROP COLUMN default_attributes_json,
    DROP COLUMN description;

ALTER TABLE map_layer_categories
    DROP FOREIGN KEY fk_map_layer_cat_parent;
ALTER TABLE map_layer_categories
    DROP INDEX idx_map_layer_cat_parent;
ALTER TABLE map_layer_categories
    DROP COLUMN description,
    DROP COLUMN icon_key,
    DROP COLUMN parent_id;
