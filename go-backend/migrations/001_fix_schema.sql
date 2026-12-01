-- =============================================================================
-- 001_fix_schema.sql
-- 目标库：ktya-blog / Ruyu-Blog（MySQL 8.0+，实测为 MySQL 9.2）
--
-- 作用：
--   1. 清理孤儿关系数据
--   2. 移除所有软删除列（项目统一改为物理删除）
--   3. 对齐外键列类型与字段长度
--   4. 补唯一约束，防止重复注册、重复绑定
--   5. 补核心查询索引
--   6. 统一字符集/排序规则
--
-- 注意：
--   * MySQL 的 DDL 会隐式提交，无法整体回滚，执行前必须备份。
--   * 本脚本按“一次执行”编写，不要重复执行。
--   * 若中途某条 DDL 失败，先修复失败原因；已成功的 DDL 不要重跑，从失败语句继续。
--   * 本脚本会删除 19 张表中的 is_deleted 列，Go 代码已同步改为物理删除。
--   * 权限表（sys_permission 等）当前有重复数据，本脚本不强行加唯一键。
--
-- 备份示例：
--   mysqldump -u root -p --single-transaction --routines --triggers \
--     ktya_blog > backup_before_001.sql
-- =============================================================================


-- =============================================================================
-- 0. 预检（只读，建议先单独执行确认）
-- =============================================================================

-- 0.1 重复用户名 / 邮箱（有结果就先处理，否则唯一键会失败）
SELECT username, COUNT(*) AS cnt
FROM sys_user
GROUP BY username
HAVING COUNT(*) > 1;

SELECT email, COUNT(*) AS cnt
FROM sys_user
WHERE email IS NOT NULL AND email <> ''
GROUP BY email
HAVING COUNT(*) > 1;

-- 0.2 重复角色标识
SELECT role_key, COUNT(*) AS cnt
FROM sys_role
GROUP BY role_key
HAVING COUNT(*) > 1;

-- 0.3 重复文章-标签关系
SELECT article_id, tag_id, COUNT(*) AS cnt
FROM t_article_tag
GROUP BY article_id, tag_id
HAVING COUNT(*) > 1;

-- 0.4 重复用户-角色关系
SELECT user_id, role_id, COUNT(*) AS cnt
FROM sys_user_role
GROUP BY user_id, role_id
HAVING COUNT(*) > 1;

-- 0.5 孤儿关系（预期：article_tag 有 14 行，article 有 1 行）
SELECT 'article_tag_missing_article' AS issue, COUNT(*) AS cnt
FROM t_article_tag at
LEFT JOIN t_article a ON a.id = at.article_id
WHERE a.id IS NULL;

SELECT 'article_tag_missing_tag' AS issue, COUNT(*) AS cnt
FROM t_article_tag at
LEFT JOIN t_tag t ON t.id = at.tag_id
WHERE t.id IS NULL;

SELECT 'article_missing_user' AS issue, COUNT(*) AS cnt
FROM t_article a
LEFT JOIN sys_user u ON u.id = a.user_id
WHERE u.id IS NULL;


-- =============================================================================
-- 1. 清理孤儿数据
-- =============================================================================

START TRANSACTION;

-- 1.1 删除指向已不存在文章/标签的关联
DELETE at
FROM t_article_tag at
LEFT JOIN t_article a ON a.id = at.article_id
LEFT JOIN t_tag t ON t.id = at.tag_id
WHERE a.id IS NULL
   OR t.id IS NULL;

-- 1.2 把作者已不存在的文章归到最早的有效用户
--     如果这是正式数据，请先人工确认作者归属，再执行本段。
SET @fallback_user_id = (
    SELECT id
    FROM sys_user
    ORDER BY id
    LIMIT 1
);

UPDATE t_article a
LEFT JOIN sys_user u ON u.id = a.user_id
SET a.user_id = @fallback_user_id
WHERE u.id IS NULL
  AND @fallback_user_id IS NOT NULL;

-- 1.3 清理剩余的孤儿用户-角色关系（当前为 0，保留为防御性操作）
DELETE ur
FROM sys_user_role ur
LEFT JOIN sys_user u ON u.id = ur.user_id
LEFT JOIN sys_role r ON r.id = ur.role_id
WHERE u.id IS NULL
   OR r.id IS NULL;

COMMIT;


-- =============================================================================
-- 1.4 移除所有软删除列（执行前已确认 is_deleted 全为 0）
--     删除后不可通过 DDL 恢复历史数据，只能从备份还原。
-- =============================================================================

ALTER TABLE sys_log            DROP COLUMN is_deleted;
ALTER TABLE sys_login_log      DROP COLUMN is_deleted;
ALTER TABLE sys_menu           DROP COLUMN is_deleted;
ALTER TABLE sys_permission     DROP COLUMN is_deleted;
ALTER TABLE sys_role           DROP COLUMN is_deleted;
ALTER TABLE sys_role_menu      DROP COLUMN is_deleted;
ALTER TABLE sys_user           DROP COLUMN is_deleted;
ALTER TABLE sys_website_info   DROP COLUMN is_deleted;
ALTER TABLE t_article          DROP COLUMN is_deleted;
ALTER TABLE t_article_tag      DROP COLUMN is_deleted;
ALTER TABLE t_black_list       DROP COLUMN is_deleted;
ALTER TABLE t_category         DROP COLUMN is_deleted;
ALTER TABLE t_comment          DROP COLUMN is_deleted;
ALTER TABLE t_favorite         DROP COLUMN is_deleted;
ALTER TABLE t_leave_word       DROP COLUMN is_deleted;
ALTER TABLE t_link             DROP COLUMN is_deleted;
ALTER TABLE t_photo            DROP COLUMN is_deleted;
ALTER TABLE t_tag              DROP COLUMN is_deleted;
ALTER TABLE t_tree_hole        DROP COLUMN is_deleted;


-- =============================================================================
-- 2. 对齐字段类型与长度
-- =============================================================================

-- 2.1 关联表主键类型与 sys_user.id / sys_role.id 对齐
--     role_id 原为 varchar(20)，这里转为 BIGINT UNSIGNED
ALTER TABLE sys_user_role
    MODIFY user_id BIGINT UNSIGNED NOT NULL COMMENT '用户id',
    MODIFY role_id BIGINT UNSIGNED NOT NULL COMMENT '角色id';

-- 2.2 文章外键类型对齐（t_article.id / sys_user.id / t_category.id 均为 BIGINT UNSIGNED）
ALTER TABLE t_article
    MODIFY user_id BIGINT UNSIGNED NOT NULL COMMENT '作者id',
    MODIFY category_id BIGINT UNSIGNED NOT NULL COMMENT '分类id';

ALTER TABLE t_article_tag
    MODIFY tag_id BIGINT UNSIGNED NOT NULL COMMENT '标签id';

ALTER TABLE t_article_ip
    MODIFY article_id BIGINT UNSIGNED NOT NULL COMMENT '文章ID';

ALTER TABLE t_banners
    MODIFY user_id BIGINT UNSIGNED NOT NULL COMMENT '上传人id';

-- 2.3 放宽过短字段，避免严格模式下插入失败
ALTER TABLE t_article
    MODIFY article_title VARCHAR(150) NOT NULL COMMENT '文章标题';

ALTER TABLE t_tag
    MODIFY tag_name VARCHAR(50) NOT NULL COMMENT '标签名称';

ALTER TABLE t_category
    MODIFY category_name VARCHAR(50) NOT NULL COMMENT '分类名';

ALTER TABLE sys_user
    MODIFY intro VARCHAR(255) DEFAULT NULL COMMENT '个人简介';


-- =============================================================================
-- 3. 唯一约束
-- =============================================================================

-- 3.1 用户：用户名、邮箱唯一（邮箱允许多个 NULL）
ALTER TABLE sys_user
    ADD UNIQUE KEY uk_username (username),
    ADD UNIQUE KEY uk_email (email);

-- 3.2 角色标识唯一
ALTER TABLE sys_role
    ADD UNIQUE KEY uk_role_key (role_key);

-- 3.3 文章-标签关系唯一
ALTER TABLE t_article_tag
    ADD UNIQUE KEY uk_article_tag (article_id, tag_id);

-- 3.4 用户-角色关系唯一
ALTER TABLE sys_user_role
    ADD UNIQUE KEY uk_user_role (user_id, role_id);

-- 3.5 点赞与收藏：同一用户对同一对象只能有一条
ALTER TABLE t_like
    ADD UNIQUE KEY uk_like (user_id, type, type_id);

ALTER TABLE t_favorite
    ADD UNIQUE KEY uk_favorite (user_id, type, type_id);

-- 3.6 角色-菜单、角色-权限唯一
ALTER TABLE sys_role_menu
    ADD UNIQUE KEY uk_role_menu (role_id, menu_id);

ALTER TABLE sys_role_permission
    ADD UNIQUE KEY uk_role_permission (role_id, permission_id);


-- =============================================================================
-- 4. 索引
-- =============================================================================

-- 4.1 文章列表、分类页、作者页、置顶
ALTER TABLE t_article
    ADD KEY idx_status_create (status, create_time),
    ADD KEY idx_category_create (category_id, create_time),
    ADD KEY idx_user_create (user_id, create_time),
    ADD KEY idx_top_create (is_top, create_time);

-- 4.2 文章-标签反向查询（article_id 已被唯一键覆盖）
ALTER TABLE t_article_tag
    ADD KEY idx_tag (tag_id);

-- 4.3 评论
ALTER TABLE t_comment
    ADD KEY idx_type_target (type, type_id, is_check),
    ADD KEY idx_parent (parent_id),
    ADD KEY idx_comment_user (comment_user_id);

-- 4.4 留言 / 树洞
ALTER TABLE t_leave_word
    ADD KEY idx_check_create (is_check, create_time),
    ADD KEY idx_user (user_id);

ALTER TABLE t_tree_hole
    ADD KEY idx_check_create (is_check, create_time),
    ADD KEY idx_user (user_id);

-- 4.5 相册 / 友链 / 黑名单
ALTER TABLE t_photo
    ADD KEY idx_parent (parent_id),
    ADD KEY idx_user (user_id);

ALTER TABLE t_link
    ADD KEY idx_check (is_check);

ALTER TABLE t_black_list
    ADD KEY idx_user (user_id),
    ADD KEY idx_ip (ip_info);

-- 4.6 菜单与权限
ALTER TABLE sys_menu
    ADD KEY idx_parent (parent_id);

ALTER TABLE sys_permission
    ADD KEY idx_menu (menu_id);

ALTER TABLE sys_role_permission
    ADD KEY idx_permission (permission_id);

ALTER TABLE sys_role_menu
    ADD KEY idx_menu (menu_id);

-- 4.7 轮播图排序
ALTER TABLE t_banners
    ADD KEY idx_sort (sort_order);


-- =============================================================================
-- 5. 字符集与排序规则统一
-- =============================================================================

ALTER TABLE t_article_ip
    CONVERT TO CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;

ALTER TABLE t_banners
    CONVERT TO CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;


-- =============================================================================
-- 6. 执行后校验
-- =============================================================================

-- 6.1 孤儿数据应为 0
SELECT 'article_tag_missing_article' AS issue, COUNT(*) AS cnt
FROM t_article_tag at
LEFT JOIN t_article a ON a.id = at.article_id
WHERE a.id IS NULL;

SELECT 'article_tag_missing_tag' AS issue, COUNT(*) AS cnt
FROM t_article_tag at
LEFT JOIN t_tag t ON t.id = at.tag_id
WHERE t.id IS NULL;

SELECT 'article_missing_user' AS issue, COUNT(*) AS cnt
FROM t_article a
LEFT JOIN sys_user u ON u.id = a.user_id
WHERE u.id IS NULL;

-- 6.2 索引是否生效（示例，检查 type 不应为 ALL）
EXPLAIN SELECT id, article_title, create_time
FROM t_article
WHERE status = 1
ORDER BY create_time DESC
LIMIT 10;

EXPLAIN SELECT at.tag_id
FROM t_article_tag at
WHERE at.article_id = 41;

-- 6.3 确认关键约束存在
SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, GROUP_CONCAT(COLUMN_NAME ORDER BY SEQ_IN_INDEX) AS cols
FROM information_schema.STATISTICS
WHERE TABLE_SCHEMA = DATABASE()
  AND INDEX_NAME LIKE 'uk_%'
GROUP BY TABLE_NAME, INDEX_NAME, NON_UNIQUE
ORDER BY TABLE_NAME, INDEX_NAME;

-- 6.4 确认软删除列已全部移除（应返回空结果）
SELECT TABLE_NAME, COLUMN_NAME
FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = DATABASE()
  AND COLUMN_NAME = 'is_deleted';


-- =============================================================================
-- 7. 可选：清理未使用对象（确认不再运行 Java 后端后再执行）
-- =============================================================================

-- QRTZ_* 共 11 张空表，未发现 Go 代码引用。
-- DROP TABLE IF EXISTS
--   QRTZ_BLOB_TRIGGERS, QRTZ_CALENDARS, QRTZ_CRON_TRIGGERS,
--   QRTZ_FIRED_TRIGGERS, QRTZ_JOB_DETAILS, QRTZ_LOCKS,
--   QRTZ_PAUSED_TRIGGER_GRPS, QRTZ_SCHEDULER_STATE,
--   QRTZ_SIMPLE_TRIGGERS, QRTZ_SIMPROP_TRIGGERS, QRTZ_TRIGGERS;

-- 权限表有重复数据，确认清理策略后再加唯一键。重复项：
--   blog:chatGpt:list  (id 135,136，同 menu 38)
--   system:log:list    (id 45,46，同 menu 26)
--   system:role:add    (id 87,88，同 menu 23)
--   测试               (id 29,32，不同 menu)
-- 清理时需同步更新 sys_role_permission.permission_id。


-- =============================================================================
-- 8. 回滚参考（DDL 已自动提交，按需手动执行）
-- =============================================================================

-- ALTER TABLE t_article
--   DROP INDEX idx_status_create,
--   DROP INDEX idx_category_create,
--   DROP INDEX idx_user_create,
--   DROP INDEX idx_top_create;
--
-- ALTER TABLE sys_user
--   DROP INDEX uk_username,
--   DROP INDEX uk_email;
--
-- ALTER TABLE sys_role
--   DROP INDEX uk_role_key;
--
-- ALTER TABLE t_article_tag
--   DROP INDEX uk_article_tag,
--   DROP INDEX idx_tag;
--
-- ALTER TABLE sys_user_role
--   DROP INDEX uk_user_role,
--   MODIFY user_id INT NOT NULL,
--   MODIFY role_id VARCHAR(20) NOT NULL;
--
-- 其余索引按第 4 节的名称逐个 DROP INDEX。
-- 字段长度和字符集如需回退，使用反向 MODIFY / CONVERT。
-- 注意：is_deleted 列已删除，无法通过 DDL 恢复历史删除状态；
--       如需回退，请从 backup_before_001.sql 还原，或重新加列（值只能为默认 0）。
-- =============================================================================
