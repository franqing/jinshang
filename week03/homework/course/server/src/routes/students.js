import Router from '@koa/router';
import db from '../database/db.js';
import { authenticateToken } from '../middleware/auth.js';
import { success, fail } from '../utils/response.js';

const router = new Router();

// 原有查询列表逻辑（未改动）
router.get('/', authenticateToken, async (ctx) => {
  const { keyword = '', className = '', status = '', courseId = '', page = 1, pageSize = 10 } = ctx.query;
  const offset = (Number(page) - 1) * Number(pageSize);

  let where = 'WHERE 1=1';
  const params = [];

  if (keyword) {
    where += ' AND (name LIKE ? OR student_no LIKE ?)';
    params.push(`%${keyword}%`, `%${keyword}%`);
  }
  if (className) {
    where += ' AND class_name = ?';
    params.push(className);
  }
  if (status) {
    where += ' AND status = ?';
    params.push(status);
  }

  let rows = db.prepare(`SELECT * FROM students ${where} ORDER BY created_at DESC`).all(...params);

  if (courseId) {
    rows = rows.filter(s => {
      const ids = JSON.parse(s.course_ids || '[]');
      return ids.includes(Number(courseId));
    });
  }

  const total = rows.length;
  const list = rows.slice(offset, offset + Number(pageSize)).map(s => ({
    ...s,
    course_ids: JSON.parse(s.course_ids || '[]'),
  }));

  success(ctx, { list, total, page: Number(page), pageSize: Number(pageSize) });
});

// 原有查询班级列表逻辑（未改动）
router.get('/classes', authenticateToken, async (ctx) => {
  const classes = db.prepare("SELECT DISTINCT class_name FROM students WHERE class_name != '' ORDER BY class_name")
    .all()
    .map(r => r.class_name);
  success(ctx, classes);
});

// 原有查询单个学生逻辑（未改动）
router.get('/:id', authenticateToken, async (ctx) => {
  const student = db.prepare('SELECT * FROM students WHERE id = ?').get(ctx.params.id);
  if (!student) {
    return fail(ctx, 404, '学生不存在');
  }
  student.course_ids = JSON.parse(student.course_ids || '[]');

  const courses = db.prepare('SELECT id, name FROM courses').all();
  const enrolledCourses = courses.filter(c => student.course_ids.includes(c.id));

  success(ctx, { ...student, enrolledCourses });
});

// 新增：创建学生接口
router.post('/', authenticateToken, async (ctx) => {
  const { name, student_no, class_name, phone = '', email = '', status, course_ids = [] } = ctx.request.body;

  // 参数校验
  if (!name) {
    return fail(ctx, 400, '学生姓名不能为空');
  }
  if (!student_no) {
    return fail(ctx, 400, '学号不能为空');
  }

  // 学号唯一性检查
  const existingStudent = db.prepare('SELECT * FROM students WHERE student_no = ?').get(student_no);
  if (existingStudent) {
    return fail(ctx, 400, '学号已存在，无法重复创建');
  }

  // 处理选课ID（转为JSON字符串存储）
  const courseIdsStr = JSON.stringify(Array.isArray(course_ids) ? course_ids : []);

  // 插入数据库
  const result = db.prepare(`
    INSERT INTO students (name, student_no, class_name, phone, email, status, course_ids, created_at, updated_at)
    VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
  `).run(
    name,
    student_no,
    class_name || '',
    phone || '',
    email || '',
    status || 'active',
    courseIdsStr
  );

  // 获取创建后的学生信息
  const student = db.prepare('SELECT * FROM students WHERE id = ?').get(result.lastInsertRowid);
  student.course_ids = JSON.parse(student.course_ids || '[]');

  // 更新课程的学生计数
  updateCourseCounts();

  ctx.status = 201;
  success(ctx, student);
});

// 新增：更新学生接口
router.put('/:id', authenticateToken, async (ctx) => {
  // 检查学生是否存在
  const existing = db.prepare('SELECT * FROM students WHERE id = ?').get(ctx.params.id);
  if (!existing) {
    return fail(ctx, 404, '学生不存在');
  }

  const { name, student_no, class_name, phone = '', email = '', status, course_ids = [] } = ctx.request.body;

  // 学号唯一性校验（排除当前学生）
  if (student_no && student_no !== existing.student_no) {
    const duplicate = db.prepare('SELECT * FROM students WHERE student_no = ? AND id != ?').get(student_no, ctx.params.id);
    if (duplicate) {
      return fail(ctx, 400, '学号已被其他学生使用');
    }
  }

  // 处理选课ID
  const courseIdsStr = JSON.stringify(Array.isArray(course_ids) ? course_ids : []);

  // 更新数据库
  db.prepare(`
    UPDATE students 
    SET name = ?, student_no = ?, class_name = ?, phone = ?, email = ?, status = ?, course_ids = ?, updated_at = CURRENT_TIMESTAMP
    WHERE id = ?
  `).run(
    name ?? existing.name,
    student_no ?? existing.student_no,
    class_name ?? existing.class_name,
    phone ?? existing.phone,
    email ?? existing.email,
    status ?? existing.status,
    courseIdsStr,
    ctx.params.id
  );

  // 获取更新后的学生信息
  const student = db.prepare('SELECT * FROM students WHERE id = ?').get(ctx.params.id);
  student.course_ids = JSON.parse(student.course_ids || '[]');

  // 更新课程的学生计数
  updateCourseCounts();

  success(ctx, student);
});

// 新增：删除学生接口
router.delete('/:id', authenticateToken, async (ctx) => {
  // 检查学生是否存在
  const existing = db.prepare('SELECT * FROM students WHERE id = ?').get(ctx.params.id);
  if (!existing) {
    return fail(ctx, 404, '学生不存在');
  }

  // 删除学生记录
  db.prepare('DELETE FROM students WHERE id = ?').run(ctx.params.id);

  // 更新课程的学生计数
  updateCourseCounts();

  success(ctx, null, '删除成功');
});

// 原有工具函数（完善逻辑）
function updateCourseCounts() {
  // 获取所有课程ID
  const courses = db.prepare('SELECT id FROM courses').all();
  // 获取所有学生的选课信息
  const students = db.prepare('SELECT course_ids FROM students').all();

  // 遍历每个课程，计算选课人数
  for (const course of courses) {
    const count = students.filter(s => {
      try {
        const ids = JSON.parse(s.course_ids || '[]');
        return ids.includes(course.id);
      } catch (e) {
        return false; // 兼容JSON解析失败的情况
      }
    }).length;
    // 更新课程的学生计数
    db.prepare('UPDATE courses SET student_count = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?').run(count, course.id);
  }
}

export default router;