-- Удаление триггеров
DROP TRIGGER IF EXISTS update_learning_progress_updated_at ON learning_progress;
DROP TRIGGER IF EXISTS update_learning_materials_updated_at ON learning_materials;
DROP TRIGGER IF EXISTS update_learning_modes_updated_at ON learning_modes;

-- Удаление функции
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Удаление таблиц в обратном порядке (из-за внешних ключей)
DROP TABLE IF EXISTS learning_progress;
DROP TABLE IF EXISTS learning_materials;
DROP TABLE IF EXISTS learning_modes;