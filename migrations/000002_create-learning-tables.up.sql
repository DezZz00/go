-- Создание таблицы режимов обучения
CREATE TABLE learning_modes (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    category VARCHAR(50) NOT NULL,
    age_group VARCHAR(20) NOT NULL,
    difficulty VARCHAR(20) NOT NULL DEFAULT 'beginner',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Создание индексов для learning_modes
CREATE INDEX idx_learning_modes_category ON learning_modes(category);
CREATE INDEX idx_learning_modes_age_group ON learning_modes(age_group);
CREATE INDEX idx_learning_modes_difficulty ON learning_modes(difficulty);
CREATE INDEX idx_learning_modes_is_active ON learning_modes(is_active);

-- Создание таблицы учебных материалов
CREATE TABLE learning_materials (
    id SERIAL PRIMARY KEY,
    learning_mode_id INTEGER NOT NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT,
    content TEXT,
    material_type VARCHAR(50) NOT NULL,
    difficulty INTEGER NOT NULL DEFAULT 1,
    estimated_time INTEGER DEFAULT 0,
    points INTEGER DEFAULT 0,
    order_index INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN DEFAULT true,
    prerequisites TEXT,
    media_url VARCHAR(500),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (learning_mode_id) REFERENCES learning_modes(id) ON DELETE CASCADE
);

-- Создание индексов для learning_materials
CREATE INDEX idx_learning_materials_learning_mode_id ON learning_materials(learning_mode_id);
CREATE INDEX idx_learning_materials_material_type ON learning_materials(material_type);
CREATE INDEX idx_learning_materials_difficulty ON learning_materials(difficulty);
CREATE INDEX idx_learning_materials_is_active ON learning_materials(is_active);
CREATE INDEX idx_learning_materials_order_index ON learning_materials(order_index);

-- Создание таблицы прогресса обучения
CREATE TABLE learning_progress (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL,
    learning_mode_id INTEGER NOT NULL,
    material_id INTEGER,
    status VARCHAR(20) NOT NULL DEFAULT 'not_started',
    score INTEGER DEFAULT 0,
    max_score INTEGER DEFAULT 0,
    time_spent INTEGER DEFAULT 0,
    attempts_count INTEGER DEFAULT 0,
    last_attempt_at TIMESTAMP,
    completed_at TIMESTAMP,
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (learning_mode_id) REFERENCES learning_modes(id) ON DELETE CASCADE,
    FOREIGN KEY (material_id) REFERENCES learning_materials(id) ON DELETE CASCADE
);

-- Создание индексов для learning_progress
CREATE INDEX idx_learning_progress_user_id ON learning_progress(user_id);
CREATE INDEX idx_learning_progress_learning_mode_id ON learning_progress(learning_mode_id);
CREATE INDEX idx_learning_progress_material_id ON learning_progress(material_id);
CREATE INDEX idx_learning_progress_status ON learning_progress(status);
CREATE INDEX idx_learning_progress_user_mode ON learning_progress(user_id, learning_mode_id);
CREATE INDEX idx_learning_progress_user_material ON learning_progress(user_id, material_id);

-- Создание уникального индекса для предотвращения дублирования прогресса
CREATE UNIQUE INDEX idx_learning_progress_user_mode_unique ON learning_progress(user_id, learning_mode_id) 
WHERE material_id IS NULL;
CREATE UNIQUE INDEX idx_learning_progress_user_material_unique ON learning_progress(user_id, material_id) 
WHERE material_id IS NOT NULL;

-- Добавление ограничений проверки
ALTER TABLE learning_modes ADD CONSTRAINT chk_learning_modes_difficulty 
CHECK (difficulty IN ('beginner', 'intermediate', 'advanced'));

ALTER TABLE learning_materials ADD CONSTRAINT chk_learning_materials_difficulty 
CHECK (difficulty >= 1 AND difficulty <= 5);

ALTER TABLE learning_materials ADD CONSTRAINT chk_learning_materials_material_type 
CHECK (material_type IN ('text', 'video', 'quiz', 'game', 'exercise'));

ALTER TABLE learning_progress ADD CONSTRAINT chk_learning_progress_status 
CHECK (status IN ('not_started', 'in_progress', 'completed', 'failed'));

ALTER TABLE learning_progress ADD CONSTRAINT chk_learning_progress_score 
CHECK (score >= 0);

ALTER TABLE learning_progress ADD CONSTRAINT chk_learning_progress_max_score 
CHECK (max_score >= 0);

ALTER TABLE learning_progress ADD CONSTRAINT chk_learning_progress_time_spent 
CHECK (time_spent >= 0);

ALTER TABLE learning_progress ADD CONSTRAINT chk_learning_progress_attempts_count 
CHECK (attempts_count >= 0);

-- Создание функции для автоматического обновления updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Создание триггеров для автоматического обновления updated_at
CREATE TRIGGER update_learning_modes_updated_at 
    BEFORE UPDATE ON learning_modes 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_learning_materials_updated_at 
    BEFORE UPDATE ON learning_materials 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_learning_progress_updated_at 
    BEFORE UPDATE ON learning_progress 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();