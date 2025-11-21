insert into articles (title, contents, username, nice, created_at) values
('first Article', 'This is the content of the first article.', 'yuki', 10, now());

insert into articles (title, contents, username, nice) values
('second Article', 'This is the content of the second article.', 'hanako', 5);

insert into comments (article_id, message, created_at) values
(1, '1st comment yeah', now());

insert into comments (article_id, message) values
(1, 'welcome');