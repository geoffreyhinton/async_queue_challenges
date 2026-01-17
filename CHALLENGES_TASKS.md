ZADD được sử dụng để làm việc với task queue vì Sorted Sets trong Redis có những đặc tính rất phù hợp cho việc quản lý hàng đợi có ưu tiên (priority queue):

1. Ordered by Score - Sắp xếp theo điểm số
# Score thấp = Priority cao
ZADD task_queue 1 "critical_bug_fix"     # Priority 1 (cao nhất)
ZADD task_queue 2 "security_patch"       # Priority 2  
ZADD task_queue 5 "feature_request"      # Priority 5
ZADD task_queue 10 "documentation"       # Priority 10 (thấp nhất)

2. Automatic Sorting - Tự động sắp xếp
Khi thêm task, Redis tự động sắp xếp theo priority:
ZRANGE task_queue 0 -1 WITHSCORES
# Kết quả: 
# 1) "critical_bug_fix"    "1"
# 2) "security_patch"      "2" 
# 3) "feature_request"     "5"
# 4) "documentation"       "10"
3. Efficient Pop Operations - Lấy task hiệu quả
# Lấy task priority cao nhất (score thấp nhất)
ZPOPMIN task_queue
# Trả về: ["critical_bug_fix", "1"]

# Hoặc lấy task priority thấp nhất trước (LIFO style)
ZPOPMAX task_queue  
# Trả về: ["documentation", "10"]
4. Dynamic Priority Updates - Cập nhật priority động
# Tăng priority của task (giảm score)
ZINCRBY task_queue -3 "feature_request"  # Từ 5 xuống 2
# Hoặc set priority mới
ZADD task_queue 1.5 "feature_request"    # Set priority 1.5
5. Use Cases thực tế
A. Job Queue với Deadline
# Score = timestamp deadline
ZADD job_queue 1641234567 "email_job_123"
ZADD job_queue 1641234590 "backup_job_456" 
ZADD job_queue 1641234550 "urgent_report_789"

# Process jobs theo thứ tự deadline
ZPOPMIN job_queue  # Lấy job deadline sớm nhất
B. Rate Limiting

# Score = timestamp khi được phép chạy lại
ZADD retry_queue 1641234600 "failed_task_1"
ZADD retry_queue 1641234700 "failed_task_2"

# Lấy tasks sẵn sàng retry (score <= hiện tại)
ZRANGEBYSCORE retry_queue 0 {current_timestamp}
C. Delayed Jobs

# Score = timestamp khi job sẽ được execute
ZADD delayed_jobs 1641234800 "send_reminder_email"
ZADD delayed_jobs 1641235000 "cleanup_temp_files"

# Check jobs ready to run
ZRANGEBYSCORE delayed_jobs 0 {now}
6. Advantages so với List-based queues

| Feature | ZADD/Sorted Sets | LIST (LPUSH/RPOP) |
|---------|------------------|-------------------|
| Priority Order | ✅ Automatic | ❌ FIFO only |
| Insert Efficiency | ✅ O(log N) | ✅ O(1) |
| Priority Updates | ✅ Easy | ❌ Phải remove + re-add |
| Range Queries | ✅ By score/rank | ❌ Limited |
| Duplicate Handling | ✅ Updates score | ❌ Allows duplicates |

7. Ví dụ Implementation Task Queue

```go
// Thêm task với priority
func AddTask(taskID string, priority int) {
    database.Exec([][]byte{
        []byte("zadd"), 
        []byte("task_queue"), 
        []byte(strconv.Itoa(priority)), 
        []byte(taskID),
    })
}

// Lấy task priority cao nhất
func GetNextTask() (string, int, bool) {
    result := database.Exec([][]byte{
        []byte("zpopmin"), 
        []byte("task_queue"),
    })
    // Parse result to get taskID and priority
}

// Update priority của task
func UpdateTaskPriority(taskID string, newPriority int) {
    database.Exec([][]byte{
        []byte("zadd"), 
        []byte("task_queue"), 
        []byte(strconv.Itoa(newPriority)), 
        []byte(taskID),
    })
}
```

Kết luận: ZADD/Sorted Sets cung cấp một cách elegant và hiệu quả để implement priority queues, delayed jobs, và các hệ thống task scheduling phức tạp mà các data structures khác khó đáp ứng được.