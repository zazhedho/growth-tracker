import { formatAge, formatBirthDate } from "../../utils/dates";
import AnimalFace from "../common/AnimalFace";

export default function ChildHeader({ child, character, today, action, children }) {
  return (
    <div className="child-header">
      <div className="child-heading">
        <h1 className="name-plate">{child.name}</h1>
        <div className="child-meta">
          <span className="chip">Lahir {formatBirthDate(child.birth_date)}</span>
          <span>{formatAge(child.birth_date, today)}</span>
        </div>
        {children}
      </div>
      <span className="character-portrait child-portrait" aria-hidden="true"><AnimalFace animal={character.animal} /></span>
      {action}
    </div>
  );
}
