// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

/// @title Campaign
/// @notice 펀딧(Fundit) 개별 캠페인 컨트랙트
/// @dev 각 캠페인은 독립적인 컨트랙트로 배포됨
contract Campaign {
    // =========================================================================
    // 상태 변수
    // =========================================================================

    /// @notice 캠페인 생성자 (자금 수령인)
    address public creator;

    /// @notice 캠페인 제목
    string public title;

    /// @notice 캠페인 설명
    string public description;

    /// @notice 목표 금액 (wei)
    uint256 public goal;

    /// @notice 마감 시간 (Unix timestamp)
    uint256 public deadline;

    /// @notice 현재까지 모금된 금액
    uint256 public totalFunded;

    /// @notice 캠페인 상태
    enum Status { Active, Successful, Failed, Withdrawn }
    Status public status;

    /// @notice 후원자별 후원 금액
    mapping(address => uint256) public contributions;

    /// @notice 후원자 목록
    address[] public contributors;

    // =========================================================================
    // 이벤트
    // =========================================================================

    /// @notice 후원 발생
    event Funded(address indexed contributor, uint256 amount, uint256 totalFunded);

    /// @notice 환불 발생
    event Refunded(address indexed contributor, uint256 amount);

    /// @notice 출금 발생
    event Withdrawn(address indexed creator, uint256 amount);

    /// @notice 캠페인 상태 변경
    event StatusChanged(Status oldStatus, Status newStatus);

    // =========================================================================
    // 생성자
    // =========================================================================

    /// @param _creator 캠페인 생성자 주소
    /// @param _title 캠페인 제목
    /// @param _description 캠페인 설명
    /// @param _goal 목표 금액 (wei)
    /// @param _durationDays 캠페인 기간 (일)
    constructor(
        address _creator,
        string memory _title,
        string memory _description,
        uint256 _goal,
        uint256 _durationDays
    ) {
        require(_creator != address(0), "Invalid creator address");
        require(_goal > 0, "Goal must be greater than 0");
        require(_durationDays > 0, "Duration must be greater than 0");

        creator = _creator;
        title = _title;
        description = _description;
        goal = _goal;
        deadline = block.timestamp + (_durationDays * 1 days);
        status = Status.Active;
    }

    // =========================================================================
    // 후원 기능
    // =========================================================================

    /// @notice 캠페인에 후원하기
    /// @dev ETH를 전송하면서 호출
    function fund() external payable {
        require(status == Status.Active, "Campaign is not active");
        require(block.timestamp < deadline, "Campaign has ended");
        require(msg.value > 0, "Must send ETH");

        // 첫 후원자인 경우 목록에 추가
        if (contributions[msg.sender] == 0) {
            contributors.push(msg.sender);
        }

        contributions[msg.sender] += msg.value;
        totalFunded += msg.value;

        emit Funded(msg.sender, msg.value, totalFunded);

        // 목표 달성 시 상태 변경
        if (totalFunded >= goal) {
            _changeStatus(Status.Successful);
        }
    }

    // =========================================================================
    // 출금 기능 (목표 달성 시)
    // =========================================================================

    /// @notice 모금된 금액 출금 (생성자만, 목표 달성 시)
    function withdraw() external {
        require(msg.sender == creator, "Only creator can withdraw");
        require(
            status == Status.Successful ||
            (block.timestamp >= deadline && totalFunded >= goal),
            "Goal not reached"
        );
        require(status != Status.Withdrawn, "Already withdrawn");

        uint256 amount = totalFunded;
        _changeStatus(Status.Withdrawn);

        // 송금 (reentrancy 방지를 위해 상태 먼저 변경)
        (bool success, ) = payable(creator).call{value: amount}("");
        require(success, "Transfer failed");

        emit Withdrawn(creator, amount);
    }

    // =========================================================================
    // 환불 기능 (목표 미달 시)
    // =========================================================================

    /// @notice 환불 받기 (마감 후 목표 미달 시)
    function refund() external {
        require(block.timestamp >= deadline, "Campaign not ended");
        require(totalFunded < goal, "Goal was reached, no refund");
        require(contributions[msg.sender] > 0, "No contribution to refund");

        // 상태 업데이트
        if (status == Status.Active) {
            _changeStatus(Status.Failed);
        }

        uint256 amount = contributions[msg.sender];
        contributions[msg.sender] = 0;

        // 송금
        (bool success, ) = payable(msg.sender).call{value: amount}("");
        require(success, "Refund failed");

        emit Refunded(msg.sender, amount);
    }

    // =========================================================================
    // 조회 기능
    // =========================================================================

    /// @notice 캠페인 요약 정보 조회
    function getSummary() external view returns (
        address _creator,
        string memory _title,
        uint256 _goal,
        uint256 _deadline,
        uint256 _totalFunded,
        uint256 _contributorCount,
        Status _status
    ) {
        return (
            creator,
            title,
            goal,
            deadline,
            totalFunded,
            contributors.length,
            status
        );
    }

    /// @notice 남은 시간 조회 (초)
    function timeLeft() external view returns (uint256) {
        if (block.timestamp >= deadline) {
            return 0;
        }
        return deadline - block.timestamp;
    }

    /// @notice 목표 달성률 조회 (%)
    function progressPercent() external view returns (uint256) {
        if (goal == 0) return 0;
        return (totalFunded * 100) / goal;
    }

    /// @notice 후원자 수 조회
    function getContributorCount() external view returns (uint256) {
        return contributors.length;
    }

    // =========================================================================
    // 내부 함수
    // =========================================================================

    function _changeStatus(Status newStatus) internal {
        Status oldStatus = status;
        status = newStatus;
        emit StatusChanged(oldStatus, newStatus);
    }
}
