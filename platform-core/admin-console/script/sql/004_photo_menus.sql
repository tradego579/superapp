-- 证件照后台菜单种子（PostgreSQL）
-- 执行：psql -U <user> -d <db> -f 004_photo_menus.sql
-- 说明：证件照业务菜单种子；按需与现网菜单 ID 对齐后执行

-- 证件照业务（一级）
INSERT INTO sys_menus (parent_id, name, title, path, component, icon, type, sort, visible, status, perms)
SELECT 0, 'PhotoBiz', '证件照业务', '/photo-biz', 'Layout', 'Camera', 1, 10, 1, 1, NULL
WHERE NOT EXISTS (SELECT 1 FROM sys_menus WHERE name = 'PhotoBiz');

INSERT INTO sys_menus (parent_id, name, title, path, component, icon, type, sort, visible, status, perms)
SELECT m.id, 'PhotoUsers', 'C端用户', '/photo/users', 'photo/user/list', '', 2, 1, 1, 1, 'photo:user:list'
FROM sys_menus m WHERE m.name = 'PhotoBiz'
AND NOT EXISTS (SELECT 1 FROM sys_menus WHERE name = 'PhotoUsers');

INSERT INTO sys_menus (parent_id, name, title, path, component, icon, type, sort, visible, status, perms)
SELECT m.id, 'PhotoSpecCategories', '规格分类', '/photo/spec/categories', 'photo/spec/category', '', 2, 2, 1, 1, 'photo:spec:list'
FROM sys_menus m WHERE m.name = 'PhotoBiz'
AND NOT EXISTS (SELECT 1 FROM sys_menus WHERE name = 'PhotoSpecCategories');

INSERT INTO sys_menus (parent_id, name, title, path, component, icon, type, sort, visible, status, perms)
SELECT m.id, 'PhotoSpecList', '规格管理', '/photo/spec/list', 'photo/spec/list', '', 2, 3, 1, 1, 'photo:spec:write'
FROM sys_menus m WHERE m.name = 'PhotoBiz'
AND NOT EXISTS (SELECT 1 FROM sys_menus WHERE name = 'PhotoSpecList');

INSERT INTO sys_menus (parent_id, name, title, path, component, icon, type, sort, visible, status, perms)
SELECT m.id, 'PhotoCloth', '换装素材', '/photo/cloth', 'photo/cloth/list', '', 2, 4, 1, 1, 'photo:cloth:write'
FROM sys_menus m WHERE m.name = 'PhotoBiz'
AND NOT EXISTS (SELECT 1 FROM sys_menus WHERE name = 'PhotoCloth');

INSERT INTO sys_menus (parent_id, name, title, path, component, icon, type, sort, visible, status, perms)
SELECT m.id, 'PhotoTasks', '制作任务', '/photo/tasks', 'photo/task/list', '', 2, 5, 1, 1, 'photo:task:list'
FROM sys_menus m WHERE m.name = 'PhotoBiz'
AND NOT EXISTS (SELECT 1 FROM sys_menus WHERE name = 'PhotoTasks');

-- 会员与交易
INSERT INTO sys_menus (parent_id, name, title, path, component, icon, type, sort, visible, status, perms)
SELECT 0, 'PhotoMember', '会员与交易', '/photo-member', 'Layout', 'Trophy', 1, 20, 1, 1, NULL
WHERE NOT EXISTS (SELECT 1 FROM sys_menus WHERE name = 'PhotoMember');

INSERT INTO sys_menus (parent_id, name, title, path, component, icon, type, sort, visible, status, perms)
SELECT m.id, 'PhotoPlans', '会员套餐', '/photo/member/plans', 'photo/member/plan', '', 2, 1, 1, 1, 'photo:plan:write'
FROM sys_menus m WHERE m.name = 'PhotoMember'
AND NOT EXISTS (SELECT 1 FROM sys_menus WHERE name = 'PhotoPlans');

INSERT INTO sys_menus (parent_id, name, title, path, component, icon, type, sort, visible, status, perms)
SELECT m.id, 'PhotoOrders', '会员订单', '/photo/orders', 'photo/order/list', '', 2, 2, 1, 1, 'photo:order:list'
FROM sys_menus m WHERE m.name = 'PhotoMember'
AND NOT EXISTS (SELECT 1 FROM sys_menus WHERE name = 'PhotoOrders');

INSERT INTO sys_menus (parent_id, name, title, path, component, icon, type, sort, visible, status, perms)
SELECT m.id, 'PhotoSubs', '订阅管理', '/photo/subscriptions', 'photo/order/subscription', '', 2, 3, 1, 1, 'photo:sub:list'
FROM sys_menus m WHERE m.name = 'PhotoMember'
AND NOT EXISTS (SELECT 1 FROM sys_menus WHERE name = 'PhotoSubs');

-- 内容运营
INSERT INTO sys_menus (parent_id, name, title, path, component, icon, type, sort, visible, status, perms)
SELECT 0, 'PhotoContent', '内容运营', '/photo-content', 'Layout', 'Postcard', 1, 30, 1, 1, NULL
WHERE NOT EXISTS (SELECT 1 FROM sys_menus WHERE name = 'PhotoContent');

INSERT INTO sys_menus (parent_id, name, title, path, component, icon, type, sort, visible, status, perms)
SELECT m.id, 'PhotoBanners', 'Banner管理', '/photo/content/banners', 'photo/content/banner', '', 2, 1, 1, 1, 'photo:content:write'
FROM sys_menus m WHERE m.name = 'PhotoContent'
AND NOT EXISTS (SELECT 1 FROM sys_menus WHERE name = 'PhotoBanners');

INSERT INTO sys_menus (parent_id, name, title, path, component, icon, type, sort, visible, status, perms)
SELECT m.id, 'PhotoReviews', '用户评价', '/photo/content/reviews', 'photo/content/review', '', 2, 2, 1, 1, 'photo:content:write'
FROM sys_menus m WHERE m.name = 'PhotoContent'
AND NOT EXISTS (SELECT 1 FROM sys_menus WHERE name = 'PhotoReviews');

INSERT INTO sys_menus (parent_id, name, title, path, component, icon, type, sort, visible, status, perms)
SELECT m.id, 'PhotoAgreements', '协议文案', '/photo/content/agreements', 'photo/content/agreement', '', 2, 3, 1, 1, 'photo:content:write'
FROM sys_menus m WHERE m.name = 'PhotoContent'
AND NOT EXISTS (SELECT 1 FROM sys_menus WHERE name = 'PhotoAgreements');

INSERT INTO sys_menus (parent_id, name, title, path, component, icon, type, sort, visible, status, perms)
SELECT m.id, 'PhotoInbox', '站内信', '/photo/content/inbox', 'photo/content/inbox', '', 2, 4, 1, 1, 'photo:content:write'
FROM sys_menus m WHERE m.name = 'PhotoContent'
AND NOT EXISTS (SELECT 1 FROM sys_menus WHERE name = 'PhotoInbox');
