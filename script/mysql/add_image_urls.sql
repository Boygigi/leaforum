-- Add image_urls column to articles table
ALTER TABLE articles ADD COLUMN image_urls TEXT DEFAULT '[]' COMMENT 'Image URLs stored as JSON string';

-- Add image_urls column to publish_articles table
ALTER TABLE publish_articles ADD COLUMN image_urls TEXT DEFAULT '[]' COMMENT 'Image URLs stored as JSON string'; 