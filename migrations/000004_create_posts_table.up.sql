CREATE TABLE IF NOT EXISTS posts (
  id SERIAL PRIMARY KEY,

  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),
  deleted_at TIMESTAMP NULL,

  user_id INTEGER NOT NULL,

  product_id INTEGER NOT NULL,
  product_name VARCHAR(100) NOT NULL,
  product_type VARCHAR(255),
  product_brand VARCHAR(255),

  category VARCHAR(255) NOT NULL,
  content TEXT NOT NULL,

  price DECIMAL(10,2) NOT NULL,
  has_promo BOOLEAN NOT NULL DEFAULT FALSE,
  discount DECIMAL(5,2) NOT NULL DEFAULT 0,

  promo_ends_at TIMESTAMP NULL,

  CONSTRAINT posts_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_posts_user_id ON posts(user_id);
CREATE INDEX IF NOT EXISTS idx_posts_deleted_at ON posts(deleted_at);