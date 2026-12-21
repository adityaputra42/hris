package rbac

// Matrix maps role code -> permission code -> data scope.
// Every user linked to an employee record also holds the Employee role.
var Matrix = buildMatrix()

func buildMatrix() map[string]map[string]Scope {
	m := make(map[string]map[string]Scope, len(Roles))
	for _, role := range Roles {
		m[role.Code] = map[string]Scope{}
	}

	grant := func(role string, scope Scope, permissions ...string) {
		for _, permission := range permissions {
			m[role][permission] = scope
		}
	}

	for _, p := range Permissions {
		grant(SuperAdmin, ScopeAll, p.Code)
	}

	grant(Employee, ScopeOwn,
		ProfileView, ProfileUpdate,
		EmployeeDocumentView,
		AttendanceView, AttendanceClock, AttendanceCorrectionView, AttendanceCorrectionRequest,
		ScheduleView,
		LeaveBalanceView, LeaveRequestView, LeaveRequestCreate, LeaveRequestCancel,
		OvertimeRequestView, OvertimeRequestCreate, OvertimeRequestCancel,
		PayslipView,
		ApprovalView, ApprovalAct, ApprovalDelegate,
		PerformanceReviewView, PerformanceReviewSelfAssess,
		NotificationView, NotificationPreferenceManage,
		DashboardEmployee,
	)
	grant(Employee, ScopeCompany, HolidayView, ShiftView)

	grant(DepartmentManager, ScopeDepartment,
		EmployeeView,
		AttendanceView, AttendanceCorrectionView,
		ScheduleView, ScheduleManage,
		LeaveBalanceView, LeaveRequestView,
		OvertimeRequestView,
		PerformanceReviewView, PerformanceReviewAssess,
		DashboardManager,
		ReportAttendance, ReportLeave, ReportOvertime,
	)

	grant(HRAdmin, ScopeCompany,
		UserView, UserCreate, UserUpdate, UserDeactivate, RoleView,
		CompanyView,
		BranchView, BranchManage,
		DepartmentView, DepartmentManage,
		PositionView, PositionManage,
		EmploymentTypeView, EmploymentTypeManage,
		EmployeeView, EmployeeCreate, EmployeeUpdate, EmployeeTerminate, EmployeeViewSensitive,
		EmployeeHistoryView, EmployeeDocumentView, EmployeeDocumentManage,
		AttendanceView, AttendanceManage, AttendanceCorrectionView, AttendanceDeviceManage,
		ShiftView, ShiftManage, ScheduleView, ScheduleManage, HolidayView, HolidayManage,
		LeaveBalanceView, LeaveRequestView, LeaveRequestCreate, LeaveRequestCancel,
		ApprovalView,
		OvertimeRequestView,
		PerformanceReviewView,
		AnnouncementCreate,
		DashboardHR,
		ReportEmployee, ReportAttendance, ReportLeave, ReportOvertime,
	)

	grant(HRManager, ScopeCompany,
		UserView, RoleView, AuditLogView,
		CompanyView,
		BranchView, DepartmentView, PositionView, EmploymentTypeView,
		EmployeeView, EmployeeHistoryView, EmployeeDocumentView, EmployeeViewSensitive,
		AttendanceView, AttendanceCorrectionView,
		ShiftView, ScheduleView, HolidayView,
		LeaveTypeManage, LeavePolicyManage, LeaveBalanceView, LeaveBalanceAdjust, LeaveRequestView,
		ApprovalView, ApprovalWorkflowManage,
		OvertimeRequestView, OvertimeRateManage,
		PayrollRunView, PayrollRunApprove,
		PerformancePeriodManage, PerformanceCriteriaManage,
		PerformanceReviewView, PerformanceReviewAssess, PerformanceReviewFinalize,
		AnnouncementCreate,
		DashboardHR, DashboardManager,
		ReportEmployee, ReportAttendance, ReportLeave, ReportOvertime, ReportTurnover,
	)

	grant(PayrollAdmin, ScopeCompany,
		CompanyView, BranchView, DepartmentView, PositionView, EmploymentTypeView,
		EmployeeView, EmployeeViewSensitive,
		AttendanceView,
		LeaveRequestView,
		OvertimeRequestView,
		SalaryStructureManage, SalaryComponentManage,
		EmployeeSalaryView, EmployeeSalaryManage,
		PayrollPeriodManage, PayrollRunView, PayrollRunCalculate, PayrollRunPublish,
		PayrollAdjustmentManage, PayslipView,
		ReportOvertime, ReportPayroll,
	)

	return m
}

func Allowed(role, permission string) (Scope, bool) {
	scope, ok := Matrix[role][permission]

	return scope, ok
}
