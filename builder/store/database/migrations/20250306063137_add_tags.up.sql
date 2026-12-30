SET statement_timeout = 0;

--bun:split

INSERT INTO tags(name, category, "group", scope, built_in, show_name) VALUES ('image-text-to-text', 'task', 'multimodal', 'model', true, 'Image text to text') ON CONFLICT (name, category, scope) DO UPDATE SET built_in = EXCLUDED.built_in;

INSERT INTO tags(name, category, "group", scope, built_in, show_name) VALUES ('text-to-video', 'task', 'computer_vision', 'model', true, 'Text to video') ON CONFLICT (name, category, scope) DO UPDATE SET built_in = EXCLUDED.built_in;

INSERT INTO tags(name, category, "group", scope, built_in, show_name) VALUES ('video-text-to-text', 'task', 'multimodal', 'model', true, 'Video text to text') ON CONFLICT (name, category, scope) DO UPDATE SET built_in = EXCLUDED.built_in;

INSERT INTO tags(name, category, "group", scope, built_in, show_name) VALUES ('any-to-any', 'task', 'multimodal', 'model', true, 'Any to any') ON CONFLICT (name, category, scope) DO UPDATE SET built_in = EXCLUDED.built_in;

INSERT INTO tags(name, category, "group", scope, built_in, show_name) VALUES ('audio-text-to-text', 'task', 'multimodal', 'model', true, 'Audio text to text') ON CONFLICT (name, category, scope) DO UPDATE SET built_in = EXCLUDED.built_in;
