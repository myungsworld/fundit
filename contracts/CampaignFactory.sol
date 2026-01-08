// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "./Campaign.sol";

/// @title CampaignFactory
/// @notice 펀딧(Fundit) 캠페인 생성 팩토리 컨트랙트
/// @dev 사용자는 이 컨트랙트를 통해 새 캠페인을 생성
contract CampaignFactory {
    // =========================================================================
    // 상태 변수
    // =========================================================================

    /// @notice 생성된 모든 캠페인 주소 목록
    address[] public campaigns;

    /// @notice 생성자별 캠페인 목록
    mapping(address => address[]) public campaignsByCreator;

    /// @notice 플랫폼 관리자
    address public owner;

    /// @notice 플랫폼 수수료 (basis points, 100 = 1%)
    uint256 public platformFee;

    // =========================================================================
    // 이벤트
    // =========================================================================

    /// @notice 새 캠페인 생성
    event CampaignCreated(
        address indexed campaignAddress,
        address indexed creator,
        string title,
        uint256 goal,
        uint256 deadline
    );

    // =========================================================================
    // 생성자
    // =========================================================================

    constructor() {
        owner = msg.sender;
        platformFee = 0; // 초기에는 수수료 없음 (나중에 추가 가능)
    }

    // =========================================================================
    // 캠페인 생성
    // =========================================================================

    /// @notice 새 캠페인 생성
    /// @param _title 캠페인 제목
    /// @param _description 캠페인 설명
    /// @param _goal 목표 금액 (wei)
    /// @param _durationDays 캠페인 기간 (일)
    /// @return 생성된 캠페인 컨트랙트 주소
    function createCampaign(
        string memory _title,
        string memory _description,
        uint256 _goal,
        uint256 _durationDays
    ) external returns (address) {
        // 새 Campaign 컨트랙트 배포
        Campaign newCampaign = new Campaign(
            msg.sender,      // 생성자
            _title,
            _description,
            _goal,
            _durationDays
        );

        address campaignAddress = address(newCampaign);

        // 목록에 추가
        campaigns.push(campaignAddress);
        campaignsByCreator[msg.sender].push(campaignAddress);

        emit CampaignCreated(
            campaignAddress,
            msg.sender,
            _title,
            _goal,
            block.timestamp + (_durationDays * 1 days)
        );

        return campaignAddress;
    }

    // =========================================================================
    // 조회 기능
    // =========================================================================

    /// @notice 전체 캠페인 수 조회
    function getCampaignCount() external view returns (uint256) {
        return campaigns.length;
    }

    /// @notice 전체 캠페인 목록 조회
    function getAllCampaigns() external view returns (address[] memory) {
        return campaigns;
    }

    /// @notice 특정 생성자의 캠페인 목록 조회
    function getCampaignsByCreator(address _creator) external view returns (address[] memory) {
        return campaignsByCreator[_creator];
    }

    /// @notice 캠페인 목록 페이징 조회
    /// @param _offset 시작 인덱스
    /// @param _limit 조회할 개수
    function getCampaignsPaginated(uint256 _offset, uint256 _limit)
        external
        view
        returns (address[] memory)
    {
        uint256 total = campaigns.length;

        if (_offset >= total) {
            return new address[](0);
        }

        uint256 end = _offset + _limit;
        if (end > total) {
            end = total;
        }

        uint256 length = end - _offset;
        address[] memory result = new address[](length);

        for (uint256 i = 0; i < length; i++) {
            result[i] = campaigns[_offset + i];
        }

        return result;
    }

    // =========================================================================
    // 관리자 기능
    // =========================================================================

    /// @notice 플랫폼 수수료 설정 (관리자만)
    function setPlatformFee(uint256 _fee) external {
        require(msg.sender == owner, "Only owner");
        require(_fee <= 1000, "Fee too high"); // 최대 10%
        platformFee = _fee;
    }

    /// @notice 관리자 변경
    function transferOwnership(address _newOwner) external {
        require(msg.sender == owner, "Only owner");
        require(_newOwner != address(0), "Invalid address");
        owner = _newOwner;
    }
}
