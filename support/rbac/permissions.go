package rbac

const (
	UserView       = "user.view"
	UserCreate     = "user.create"
	UserUpdate     = "user.update"
	UserDeactivate = "user.deactivate"
	UserAssignRole = "user.assign_role"
	RoleView       = "role.view"
	RoleManage     = "role.manage"
	PermissionView = "permission.view"
	SessionManage  = "session.manage"
	AuditLogView   = "audit_log.view"

	CompanyView          = "company.view"
	CompanyManage        = "company.manage"
	BranchView           = "branch.view"
	BranchManage         = "branch.manage"
	DepartmentView       = "department.view"
	DepartmentManage     = "department.manage"
	PositionView         = "position.view"
	PositionManage       = "position.manage"
	EmploymentTypeView   = "employment_type.view"
	EmploymentTypeManage = "employment_type.manage"

	EmployeeView           = "employee.view"
	EmployeeCreate         = "employee.create"
	EmployeeUpdate         = "employee.update"
	EmployeeTerminate      = "employee.terminate"
	EmployeeViewSensitive  = "employee.view_sensitive"
	EmployeeHistoryView    = "employee_history.view"
	EmployeeDocumentView   = "employee_document.view"
	EmployeeDocumentManage = "employee_document.manage"
	ProfileView            = "profile.view"
	ProfileUpdate          = "profile.update"

	AttendanceView              = "attendance.view"
	AttendanceClock             = "attendance.clock"
	AttendanceManage            = "attendance.manage"
	AttendanceCorrectionView    = "attendance_correction.view"
	AttendanceCorrectionRequest = "attendance_correction.request"
	AttendanceDeviceManage      = "attendance_device.manage"

	ShiftView      = "shift.view"
	ShiftManage    = "shift.manage"
	ScheduleView   = "schedule.view"
	ScheduleManage = "schedule.manage"
	HolidayView    = "holiday.view"
	HolidayManage  = "holiday.manage"

	LeaveTypeManage    = "leave_type.manage"
	LeavePolicyManage  = "leave_policy.manage"
	LeaveBalanceView   = "leave_balance.view"
	LeaveBalanceAdjust = "leave_balance.adjust"
	LeaveRequestView   = "leave_request.view"
	LeaveRequestCreate = "leave_request.create"
	LeaveRequestCancel = "leave_request.cancel"

	ApprovalView           = "approval.view"
	ApprovalAct            = "approval.act"
	ApprovalDelegate       = "approval.delegate"
	ApprovalWorkflowManage = "approval_workflow.manage"

	OvertimeRequestView   = "overtime_request.view"
	OvertimeRequestCreate = "overtime_request.create"
	OvertimeRequestCancel = "overtime_request.cancel"
	OvertimeRateManage    = "overtime_rate.manage"

	SalaryStructureManage   = "salary_structure.manage"
	SalaryComponentManage   = "salary_component.manage"
	EmployeeSalaryView      = "employee_salary.view"
	EmployeeSalaryManage    = "employee_salary.manage"
	PayrollPeriodManage     = "payroll_period.manage"
	PayrollRunView          = "payroll_run.view"
	PayrollRunCalculate     = "payroll_run.calculate"
	PayrollRunApprove       = "payroll_run.approve"
	PayrollRunPublish       = "payroll_run.publish"
	PayrollAdjustmentManage = "payroll_adjustment.manage"
	PayslipView             = "payslip.view"

	PerformancePeriodManage     = "performance_period.manage"
	PerformanceCriteriaManage   = "performance_criteria.manage"
	PerformanceReviewView       = "performance_review.view"
	PerformanceReviewSelfAssess = "performance_review.self_assess"
	PerformanceReviewAssess     = "performance_review.assess"
	PerformanceReviewFinalize   = "performance_review.finalize"

	NotificationView             = "notification.view"
	NotificationPreferenceManage = "notification_preference.manage"
	AnnouncementCreate           = "announcement.create"

	DashboardHR       = "dashboard.hr"
	DashboardManager  = "dashboard.manager"
	DashboardEmployee = "dashboard.employee"

	ReportEmployee   = "report.employee"
	ReportAttendance = "report.attendance"
	ReportLeave      = "report.leave"
	ReportOvertime   = "report.overtime"
	ReportPayroll    = "report.payroll"
	ReportTurnover   = "report.turnover"
)

var Permissions = []PermissionDef{
	{UserView, "Lihat akun pengguna", ""},
	{UserCreate, "Buat akun pengguna", ""},
	{UserUpdate, "Ubah akun pengguna", ""},
	{UserDeactivate, "Aktifkan/nonaktifkan akun", ""},
	{UserAssignRole, "Tetapkan role ke pengguna", ""},
	{RoleView, "Lihat role", ""},
	{RoleManage, "Kelola role dan permission role", ""},
	{PermissionView, "Lihat daftar permission", ""},
	{SessionManage, "Kelola/cabut sesi pengguna", ""},
	{AuditLogView, "Lihat audit log", ""},
	{CompanyView, "Lihat perusahaan", ""},
	{CompanyManage, "Kelola perusahaan", ""},
	{BranchView, "Lihat cabang", ""},
	{BranchManage, "Kelola cabang", ""},
	{DepartmentView, "Lihat departemen", ""},
	{DepartmentManage, "Kelola departemen dan manager departemen", ""},
	{PositionView, "Lihat jabatan", ""},
	{PositionManage, "Kelola jabatan", ""},
	{EmploymentTypeView, "Lihat tipe kepegawaian", ""},
	{EmploymentTypeManage, "Kelola tipe kepegawaian", ""},
	{EmployeeView, "Lihat data karyawan", ""},
	{EmployeeCreate, "Tambah karyawan", ""},
	{EmployeeUpdate, "Ubah data karyawan", ""},
	{EmployeeTerminate, "Terminasi karyawan", ""},
	{EmployeeViewSensitive, "Lihat data sensitif (NIK, NPWP, rekening)", ""},
	{EmployeeHistoryView, "Lihat histori karyawan", ""},
	{EmployeeDocumentView, "Lihat dokumen karyawan", ""},
	{EmployeeDocumentManage, "Kelola dokumen karyawan", ""},
	{ProfileView, "Lihat profil sendiri", ""},
	{ProfileUpdate, "Ubah profil sendiri", ""},
	{AttendanceView, "Lihat kehadiran", ""},
	{AttendanceClock, "Clock in/out", ""},
	{AttendanceManage, "Input/ubah kehadiran manual", ""},
	{AttendanceCorrectionView, "Lihat koreksi kehadiran", ""},
	{AttendanceCorrectionRequest, "Ajukan koreksi kehadiran", ""},
	{AttendanceDeviceManage, "Kelola perangkat kehadiran", ""},
	{ShiftView, "Lihat shift", ""},
	{ShiftManage, "Kelola shift", ""},
	{ScheduleView, "Lihat jadwal kerja", ""},
	{ScheduleManage, "Kelola jadwal dan penugasan shift", ""},
	{HolidayView, "Lihat hari libur", ""},
	{HolidayManage, "Kelola hari libur", ""},
	{LeaveTypeManage, "Kelola jenis cuti", ""},
	{LeavePolicyManage, "Kelola kebijakan cuti", ""},
	{LeaveBalanceView, "Lihat saldo cuti", ""},
	{LeaveBalanceAdjust, "Penyesuaian saldo cuti", ""},
	{LeaveRequestView, "Lihat pengajuan cuti", ""},
	{LeaveRequestCreate, "Ajukan cuti", ""},
	{LeaveRequestCancel, "Batalkan pengajuan cuti", ""},
	{ApprovalView, "Lihat approval (pending dan histori)", ""},
	{ApprovalAct, "Approve/reject sebagai approver", ""},
	{ApprovalDelegate, "Delegasikan approval", ""},
	{ApprovalWorkflowManage, "Kelola konfigurasi workflow approval", ""},
	{OvertimeRequestView, "Lihat pengajuan lembur", ""},
	{OvertimeRequestCreate, "Ajukan lembur", ""},
	{OvertimeRequestCancel, "Batalkan pengajuan lembur", ""},
	{OvertimeRateManage, "Kelola tarif lembur", ""},
	{SalaryStructureManage, "Kelola struktur gaji", ""},
	{SalaryComponentManage, "Kelola komponen gaji", ""},
	{EmployeeSalaryView, "Lihat gaji karyawan", ""},
	{EmployeeSalaryManage, "Kelola penetapan gaji karyawan", ""},
	{PayrollPeriodManage, "Kelola periode payroll", ""},
	{PayrollRunView, "Lihat payroll run", ""},
	{PayrollRunCalculate, "Hitung payroll", ""},
	{PayrollRunApprove, "Setujui payroll", ""},
	{PayrollRunPublish, "Publikasikan payroll", ""},
	{PayrollAdjustmentManage, "Kelola penyesuaian/revisi payroll", ""},
	{PayslipView, "Lihat payslip", ""},
	{PerformancePeriodManage, "Kelola periode kinerja", ""},
	{PerformanceCriteriaManage, "Kelola KPI/kriteria", ""},
	{PerformanceReviewView, "Lihat penilaian kinerja", ""},
	{PerformanceReviewSelfAssess, "Isi self-assessment", ""},
	{PerformanceReviewAssess, "Isi penilaian manager", ""},
	{PerformanceReviewFinalize, "Finalisasi skor kinerja", ""},
	{NotificationView, "Lihat notifikasi", ""},
	{NotificationPreferenceManage, "Kelola preferensi notifikasi", ""},
	{AnnouncementCreate, "Buat pengumuman HR", ""},
	{DashboardHR, "Dashboard HR", ""},
	{DashboardManager, "Dashboard manager", ""},
	{DashboardEmployee, "Dashboard karyawan", ""},
	{ReportEmployee, "Laporan karyawan", ""},
	{ReportAttendance, "Laporan kehadiran", ""},
	{ReportLeave, "Laporan cuti", ""},
	{ReportOvertime, "Laporan lembur", ""},
	{ReportPayroll, "Laporan payroll", ""},
	{ReportTurnover, "Laporan turnover", ""},
}
